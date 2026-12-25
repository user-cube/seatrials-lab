#!/bin/bash
# Istio with an ingress gateway, and three mistakes in the objects of an application.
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
say web web v1 1 80
say api api v1 1 80
for v in v1 v2; do say reviews-$v reviews $v 1 80; done
for app in web api reviews; do svc $app 80; done
kubectl patch service api -n shop --type=json -p '[{"op":"replace","path":"/spec/ports/0/name","value":"tcp-api"}]'
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: shop
  namespace: shop
spec:
  selector:
    istio: ingress-gateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [shop.example.com]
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
kind: DestinationRule
metadata:
  name: reviews
  namespace: shop
spec:
  host: reviews
  subsets:
    - name: v1
      labels: {version: v1}
    - name: v2
      labels: {version: "2"}
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: reviews
  namespace: shop
spec:
  hosts: [reviews]
  http:
    - match:
        - headers:
            x-group:
              exact: beta
      route:
        - destination:
            host: reviews
            subset: v2
    - route:
        - destination:
            host: reviews
            subset: v1
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: api
  namespace: shop
spec:
  hosts: [api]
  http:
    - match:
        - uri:
            prefix: /list
      rewrite:
        uri: /v2/list
      route:
        - destination:
            host: api
    - route:
        - destination:
            host: api
EOF
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
