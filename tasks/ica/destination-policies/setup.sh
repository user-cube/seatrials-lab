#!/bin/bash
# Istio, an application with 4 Pods that say their name, and a slow one.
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
kubectl create deployment web -n shop --image=nginx:alpine
kubectl create configmap app -n shop --from-file=app.py=/dev/stdin <<'EOF'
import http.server
import os
import socketserver
import time


class App(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        time.sleep(10 if self.path.startswith('/slow') else float(os.environ.get('DELAY', '0')))
        self.send_response(int(os.environ.get('CODE', '200')))
        self.end_headers()
        self.wfile.write(b'ok\n')

    def log_message(self, form, *args):
        print(form % args, flush=True)


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


Server(('', 8080), App).serve_forever()
EOF
# py <deployment> <label app> <replicas> <variable> <value>
py() {
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $1
  namespace: shop
spec:
  replicas: $3
  selector:
    matchLabels: {app: $2, set: $1}
  template:
    metadata:
      labels: {app: $2, set: $1}
    spec:
      containers:
        - name: app
          image: python:3-alpine
          command: [python3, /app/app.py]
          env:
            - name: $4
              value: "$5"
          volumeMounts:
            - name: app
              mountPath: /app
      volumes:
        - name: app
          configMap:
            name: app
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
kubectl create configmap cart -n shop --from-file=default.conf=/dev/stdin <<'EOF'
server {
  listen 80;
  default_type text/plain;
  location / { return 200 "$hostname\n"; }
}
EOF
kubectl create deployment cart -n shop --image=nginx:alpine --replicas=4 --dry-run=client -o json |
  jq '.spec.template.spec.volumes = [{name: "conf", configMap: {name: "cart"}}] | .spec.template.spec.containers[0].volumeMounts = [{name: "conf", mountPath: "/etc/nginx/conf.d"}]' | kubectl apply -f -
py search search 1 DELAY 0.5
svc cart 80
svc search 8080
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
