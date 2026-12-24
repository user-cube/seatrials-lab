#!/bin/bash
# The Gateway API with Istio, cert-manager with an authority of its own, and an application with HTTP.
set -euo pipefail
version=1.32.2
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=c227513cc33f90c84c303d50642eee987c3a9081a1a07ed8a989625503abc9e1 ;;
  arm64) sum=6c264cd9f87c89d41caedaa42b36159ceebe7d41d8110ff140779311042258db ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.7.0/standard-install.yaml > /dev/null
kubectl wait --for=condition=Established --timeout=60s \
  crd/gateways.gateway.networking.k8s.io crd/httproutes.gateway.networking.k8s.io
istioctl install -y --set profile=minimal \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
curl -fsSL https://github.com/cert-manager/cert-manager/releases/download/v1.22.0/cert-manager.yaml |
  sed 's#^\( *\)- --cluster-resource-namespace=.*#&\n\1- --enable-gateway-api#' | kubectl apply --server-side -f - > /dev/null
for name in cert-manager cert-manager-cainjector cert-manager-webhook; do
  kubectl rollout status deployment/$name -n cert-manager --timeout=180s
done
kubectl create namespace shop
for _ in $(seq 30); do
  if kubectl apply -f - <<'EOF'; then break; fi
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: self-signed
  namespace: shop
spec:
  selfSigned: {}
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: lab-ca
  namespace: shop
spec:
  isCA: true
  commonName: lab-ca
  secretName: lab-ca
  issuerRef:
    name: self-signed
---
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: lab-ca
  namespace: shop
spec:
  ca:
    secretName: lab-ca
EOF
  sleep 2
done
kubectl wait certificate/lab-ca issuer/lab-ca -n shop --for=condition=Ready --timeout=90s
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: store
  namespace: shop
data:
  default.conf: |
    server {
      listen 80;
      location / { return 200 "store\n"; }
    }
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: store
  namespace: shop
spec:
  selector:
    matchLabels:
      app: store
  template:
    metadata:
      labels:
        app: store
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
            name: store
---
apiVersion: v1
kind: Service
metadata:
  name: store
  namespace: shop
spec:
  selector:
    app: store
  ports:
    - port: 80
---
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: web
  namespace: shop
  annotations:
    networking.istio.io/service-type: ClusterIP
spec:
  gatewayClassName: istio
  listeners:
    - name: http
      protocol: HTTP
      port: 80
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: store
  namespace: shop
spec:
  parentRefs:
    - name: web
  hostnames: [shop.example.com]
  rules:
    - backendRefs:
        - name: store
          port: 80
EOF
kubectl rollout status deployment/store -n shop --timeout=120s
kubectl wait gateway/web -n shop --for=condition=Programmed --timeout=120s
