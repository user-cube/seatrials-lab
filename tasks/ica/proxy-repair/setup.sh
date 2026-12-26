#!/bin/bash
# Istio, an application that accepts only mutual TLS, and three clients with faults.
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
  kubectl create configmap "$1" -n bank --from-file=default.conf=/dev/stdin <<EOF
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
  namespace: bank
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
for ns in bank outside; do kubectl create namespace $ns; done
kubectl label namespace bank istio-injection=enabled
say ledger ledger v1 1 80
kubectl expose deployment ledger -n bank --port=80
kubectl create deployment client -n outside --image=nginx:alpine
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: default
  namespace: bank
spec:
  mtls:
    mode: STRICT
---
apiVersion: networking.istio.io/v1
kind: Sidecar
metadata:
  name: cart
  namespace: shop
spec:
  workloadSelector:
    labels:
      app: cart
  egress:
    - hosts: ["./*", "istio-system/*"]
EOF
# create <name> <change to the template of the Pods>
create() {
  kubectl create deployment "$1" -n shop --image=nginx:alpine --dry-run=client -o json |
    jq ".spec.template.metadata |= (. * $2)" | kubectl apply -f -
}
create web '{labels: {"sidecar.istio.io/inject": "false"}}'
create cart '{}'
create jobs '{annotations: {"traffic.sidecar.istio.io/excludeOutboundPorts": "80"}}'
kubectl rollout status deployment/ledger -n bank --timeout=180s
kubectl rollout status deployment/client -n outside --timeout=180s
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
