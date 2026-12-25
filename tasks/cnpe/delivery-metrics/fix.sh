#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: delivery
  namespace: delivery
  labels:
    prometheus: main
spec:
  groups:
    - name: delivery
      rules:
        - record: team:deployments:rate5m
          expr: sum by (team) (rate(deployments_total[5m]))
        - record: team:change_fail:ratio_rate5m
          expr: |
            sum by (team) (rate(deployments_total{result="failure"}[5m]))
              / sum by (team) (rate(deployments_total[5m]))
        - record: team:change_lead_time_seconds:mean5m
          expr: |
            sum by (team) (rate(deployment_lead_time_seconds_sum[5m]))
              / sum by (team) (rate(deployment_lead_time_seconds_count[5m]))
EOF
for _ in $(seq 60); do
  [ "$(curl -s -G http://localhost:30090/api/v1/query --data-urlencode 'query=count(team:change_lead_time_seconds:mean5m)' | jq -r '.data.result[0].value[1] // 0')" = 3 ] && break
  sleep 3
done
curl -s -G http://localhost:30090/api/v1/query --data-urlencode 'query=topk(1, team:change_fail:ratio_rate5m)' |
  jq -r '.data.result[0].metric.team' | sudo tee /opt/worst-team.txt
