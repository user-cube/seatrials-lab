#!/bin/bash
# An exporter with the deployments of three teams. The team with the most failures is not always the same.
set -euo pipefail
kubectl create namespace delivery
kubectl create configmap exporter -n delivery --from-file=app.py=/dev/stdin <<'EOF'
"""Answers with the deployments of each team, as Prometheus reads them."""
import json, os, time
from http.server import BaseHTTPRequestHandler, HTTPServer
start, teams = time.time(), json.loads(os.environ["TEAMS"])
class App(BaseHTTPRequestHandler):
    def do_GET(self):
        t, lines = time.time() - start, []
        lines.append("# TYPE deployments_total counter")
        for team, (rate, fail, lead) in teams.items():
            lines.append('deployments_total{team="%s",result="success"} %f' % (team, t * rate * (1 - fail)))
            lines.append('deployments_total{team="%s",result="failure"} %f' % (team, t * rate * fail))
        lines.append("# TYPE deployment_lead_time_seconds summary")
        for team, (rate, fail, lead) in teams.items():
            lines.append('deployment_lead_time_seconds_sum{team="%s"} %f' % (team, t * rate * lead))
            lines.append('deployment_lead_time_seconds_count{team="%s"} %f' % (team, t * rate))
        self.send_response(200); self.send_header("Content-Type", "text/plain; version=0.0.4"); self.end_headers()
        self.wfile.write(("\n".join(lines) + "\n").encode())
    def log_message(self, *args): pass
HTTPServer(("", 8080), App).serve_forever()
EOF
# rate, part that fails, lead time in seconds
case $((RANDOM % 3)) in
  0) teams='{"blue":[0.4,0.4,3600],"green":[0.8,0.1,1800],"red":[2,0.2,7200]}' ;;
  1) teams='{"blue":[2,0.2,1800],"green":[0.4,0.4,7200],"red":[0.8,0.1,3600]}' ;;
  2) teams='{"blue":[0.8,0.1,7200],"green":[2,0.2,3600],"red":[0.4,0.4,1800]}' ;;
esac
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: exporter
  namespace: delivery
spec:
  selector:
    matchLabels: {app: exporter}
  template:
    metadata:
      labels: {app: exporter}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: python:3-alpine
          command: [python3, /app/app.py]
          env: [{name: TEAMS, value: '$teams'}]
          volumeMounts: [{name: app, mountPath: /app}]
      volumes: [{name: app, configMap: {name: exporter}}]
---
apiVersion: v1
kind: Service
metadata:
  name: exporter
  namespace: delivery
  labels: {app: exporter}
spec:
  selector: {app: exporter}
  ports: [{name: metrics, port: 8080}]
---
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: exporter
  namespace: delivery
  labels: {prometheus: main}
spec:
  selector: {matchLabels: {app: exporter}}
  endpoints: [{port: metrics}]
EOF
kubectl rollout status deployment/exporter -n delivery --timeout=180s
for _ in $(seq 60); do kubectl get statefulset prometheus-main -n monitoring >/dev/null 2>&1 && break; sleep 2; done
kubectl rollout status statefulset/prometheus-main -n monitoring --timeout=300s
# The task starts when Prometheus has the numbers.
for _ in $(seq 60); do
  [ "$(curl -s -G http://localhost:30090/api/v1/query --data-urlencode 'query=count(rate(deployments_total[1m]))' | jq -r '.data.result[0].value[1] // 0')" = 6 ] && break
  sleep 3
done
