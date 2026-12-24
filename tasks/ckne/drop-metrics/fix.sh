#!/bin/bash
set -euo pipefail
cilium upgrade --version 1.20.6 --reuse-values \
  --set-string 'hubble.metrics.enabled={drop:labelsContext=source_namespace\,destination_namespace}'
kubectl rollout restart daemonset/cilium -n kube-system
kubectl rollout status daemonset/cilium -n kube-system --timeout=180s
for _ in $(seq 30); do
  curl -s http://10.110.0.11:30090/api/v1/query --data-urlencode \
    'query=topk(1, sum by (source_namespace) (hubble_drop_total{destination_namespace="data"}))' |
    jq -r '.data.result[] | select((.value[1] | tonumber) >= 20) | .metric.source_namespace' > /opt/namespace.txt
  if [ -s /opt/namespace.txt ]; then exit 0; fi
  sleep 3
done
echo "Prometheus has no refused packets" >&2
exit 1
