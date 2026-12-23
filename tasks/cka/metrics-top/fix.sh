#!/bin/bash
set -euo pipefail
kubectl get deployment metrics-server -n kube-system -o json |
  jq '.spec.template.spec.containers[0].args |= (map(select(startswith("--kubelet-preferred-address-types") | not)) + ["--kubelet-preferred-address-types=InternalIP", "--kubelet-insecure-tls"])' |
  kubectl replace -f -
kubectl rollout status deployment/metrics-server -n kube-system --timeout=180s
# The first numbers come after one or two rounds of 15 seconds. Until then, kubectl top fails.
for _ in $(seq 30); do
  top=$(kubectl top pods -n batch --no-headers --sort-by=cpu 2>/dev/null | awk 'NR==1 {print $1}') || true
  if [ -n "$top" ]; then echo "$top" > /opt/top-pod.txt; exit 0; fi
  sleep 3
done
echo "the Metrics API does not answer" >&2
exit 1
