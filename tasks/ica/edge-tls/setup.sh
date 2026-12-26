#!/bin/bash
# Istio with an ingress gateway, two applications behind it, and certificates.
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
cat > /tmp/istio.yaml <<'EOF'
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: minimal
  components:
    ingressGateways:
      - name: istio-ingressgateway
        enabled: true
        k8s:
          service:
            type: NodePort
            ports:
              - name: http2
                port: 80
                targetPort: 8080
                nodePort: 30080
              - name: https
                port: 443
                targetPort: 8443
                nodePort: 30443
EOF
istioctl install -y -f /tmp/istio.yaml \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
rm /tmp/istio.yaml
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
for app in web api; do
  say $app $app v1 1 80
  svc $app 80
done
mkdir -p /opt/tls
cd /opt/tls
work=$(mktemp -d)
# ca <file> <name>: a certificate authority. Its private key does not stay.
ca() { openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj "/CN=$2" -keyout "$work/$1" -out "$1.crt"; }
# cert <file> <name> <authority>
cert() {
  openssl req -newkey rsa:2048 -nodes -subj "/CN=$2" -keyout "$1.private" -out "$work/request"
  openssl x509 -req -in "$work/request" -CA "$3.crt" -CAkey "$work/$3" -CAcreateserial -CAserial "$work/serial" -days 3650 -extfile <(echo "subjectAltName=DNS:$2") -out "$1.crt"
}
ca ca 'Lab CA'
ca clients-ca 'Lab CA for clients'
cert shop shop.example.com ca
cert partners partners.example.com ca
cert client client.example.com clients-ca
rm -r "$work"
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: shop
  namespace: shop
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [shop.example.com, partners.example.com]
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: shop
  namespace: shop
spec:
  hosts: [shop.example.com]
  gateways: [shop]
  http:
    - route:
        - destination:
            host: web
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: partners
  namespace: shop
spec:
  hosts: [partners.example.com]
  gateways: [shop]
  http:
    - route:
        - destination:
            host: api
EOF
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
