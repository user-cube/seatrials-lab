#!/bin/bash
# Istio, an API, and the tokens of a login.
set -euo pipefail
version=1.31.6
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=839e7d6eb069825c1c434f3c0e84f39e4173d61ab4830d18fa130f641be4e4b0 ;;
  arm64) sum=0c8e4ca6d93f9ebeab2aff21abffd32e0195b3b0c39fee34f89b9c329a8fffb6 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
istioctl install -y --set profile=minimal \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
kubectl create namespace shop
kubectl label namespace shop istio-injection=enabled
# say <deployment> <label app> <version> <replicas> <port>: nginx that answers with its name and the path.
say() {
  kubectl create configmap "$1" -n shop --from-file=default.conf=/dev/stdin <<EOF
server {
  listen $5;
  default_type text/plain;
  location / { return 200 "$2 $3 \$request_uri\\n"; }
}
EOF
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $1
  namespace: shop
spec:
  replicas: $4
  selector:
    matchLabels: {app: $2, version: $3}
  template:
    metadata:
      labels: {app: $2, version: $3}
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          volumeMounts:
            - name: conf
              mountPath: /etc/nginx/conf.d
      volumes:
        - name: conf
          configMap:
            name: $1
EOF
}
kubectl create deployment web -n shop --image=nginx:alpine
# svc <name> <target port>
svc() {
  kubectl apply -f - <<EOF
apiVersion: v1
kind: Service
metadata:
  name: $1
  namespace: shop
spec:
  selector:
    app: $1
  ports:
    - name: http
      port: 80
      targetPort: $2
EOF
}
say api api v1 1 80
svc api 80
# The login: a key pair that signs, its public part, and the tokens. The private part does not stay.
mkdir -p /opt/login
work=$(mktemp -d)
b64() { openssl base64 -A | tr '+/' '-_' | tr -d '='; }
# token <signer> <user> <group>
token() {
  local text now
  now=$(date +%s)
  text=$(printf '{"alg":"RS256","typ":"JWT","kid":"login"}' | b64).$(printf '{"iss":"https://login.example.com","sub":"%s","group":"%s","iat":%s,"exp":%s}' "$2" "$3" "$now" $((now + 315360000)) | b64)
  echo "$text.$(printf '%s' "$text" | openssl dgst -sha256 -sign "$work/$1" -binary | b64)"
}
openssl genrsa -out "$work/login" 2048
openssl genrsa -out "$work/other" 2048
n=$(openssl rsa -in "$work/login" -noout -modulus | cut -d= -f2 | python3 -c 'import sys; sys.stdout.buffer.write(bytes.fromhex(sys.stdin.read().strip()))' | b64)
echo "{\"keys\":[{\"kty\":\"RSA\",\"use\":\"sig\",\"alg\":\"RS256\",\"kid\":\"login\",\"n\":\"$n\",\"e\":\"AQAB\"}]}" > /opt/login/jwks.json
token login ana users > /opt/login/ana.txt
token login rui admins > /opt/login/rui.txt
# The same login and the same group, but signed by somebody else.
token other rui admins > /opt/login/.false.txt
rm -r "$work"
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
