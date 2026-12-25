#!/bin/bash
# Two services that count their requests. One of them, not always the same, has errors.
set -euo pipefail
kubectl create namespace shop
kubectl create configmap metrics -n shop --from-file=app.py=/dev/stdin <<'EOF'
"""Answers with the number of requests of a service, as Prometheus reads it."""
import os, time
from http.server import BaseHTTPRequestHandler, HTTPServer
start, errors = time.time(), float(os.environ["ERRORS"])
class App(BaseHTTPRequestHandler):
    def do_GET(self):
        total = (time.time() - start) * 20
        lines = ["# TYPE http_requests_total counter",
                 'http_requests_total{code="200"} %d' % (total * (1 - errors)),
                 'http_requests_total{code="500"} %d' % (total * errors)]
        self.send_response(200); self.send_header("Content-Type", "text/plain; version=0.0.4"); self.end_headers()
        self.wfile.write(("\n".join(lines) + "\n").encode())
    def log_message(self, *args): pass
HTTPServer(("", 8080), App).serve_forever()
EOF
names=(orders catalog)
bad=${names[RANDOM % 2]}
for name in "${names[@]}"; do
  errors=0.01; if [ "$name" = "$bad" ]; then errors=0.2; fi
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: shop
spec:
  selector:
    matchLabels: {app: $name}
  template:
    metadata:
      labels: {app: $name}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: python:3-alpine
          command: [python3, /app/app.py]
          env: [{name: ERRORS, value: "$errors"}]
          ports: [{containerPort: 8080}]
          volumeMounts: [{name: app, mountPath: /app}]
      volumes: [{name: app, configMap: {name: metrics}}]
---
apiVersion: v1
kind: Service
metadata:
  name: $name
  namespace: shop
  labels: {team: shop}
spec:
  selector: {app: $name}
  ports: [{name: metrics, port: 8080}]
EOF
done
for name in "${names[@]}"; do kubectl rollout status deployment/$name -n shop --timeout=180s; done
for _ in $(seq 60); do kubectl get statefulset prometheus-main -n monitoring >/dev/null 2>&1 && break; sleep 2; done
kubectl rollout status statefulset/prometheus-main -n monitoring --timeout=300s
