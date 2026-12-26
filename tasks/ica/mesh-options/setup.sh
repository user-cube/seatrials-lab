#!/bin/bash
# Istio from a file, and an application that waits for its ingress gateway.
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
mkdir -p /opt/istio
cat > /opt/istio/mesh.yaml <<'EOF'
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: minimal
  meshConfig:
    defaultConfig:
      # The application starts only when its proxy is ready.
      holdApplicationUntilProxyStarts: true
  values:
    # Less memory and CPU than usual, so that Istio fits in the lab.
    pilot:
      resources:
        requests:
          cpu: 50m
          memory: 128Mi
    global:
      proxy:
        resources:
          requests:
            cpu: 10m
            memory: 40Mi
EOF
istioctl install -y -f /opt/istio/mesh.yaml < /dev/null
kubectl create namespace shop
kubectl label namespace shop istio-injection=enabled
for app in web api; do
  kubectl create deployment $app -n shop --image=nginx:alpine
  kubectl expose deployment $app -n shop --port=80
done
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: web
  namespace: shop
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: ["*"]
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: web
  namespace: shop
spec:
  hosts: ["*"]
  gateways: [web]
  http:
    - route:
        - destination:
            host: web
EOF
for app in web api; do kubectl rollout status deployment/$app -n shop --timeout=180s; done
