#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: shop
  namespace: shop
  labels:
    prometheus: main
spec:
  selector:
    matchLabels:
      team: shop
  endpoints:
    - port: metrics
      interval: 5s
---
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: shop
  namespace: shop
  labels:
    prometheus: main
spec:
  groups:
    - name: shop
      rules:
        - alert: TooManyErrors
          expr: |
            sum by (service) (rate(http_requests_total{namespace="shop", code=~"5.."}[1m]))
              / sum by (service) (rate(http_requests_total{namespace="shop"}[1m])) > 0.05
          for: 30s
          labels:
            severity: page
          annotations:
            summary: The service {{ $labels.service }} has {{ $value | humanizePercentage }} of errors
EOF
for _ in $(seq 60); do
  curl -s http://localhost:30090/api/v1/alerts | jq -e 'any(.data.alerts[]; .state == "firing")' >/dev/null && break
  sleep 5
done
