#!/bin/bash
set -euo pipefail
for n in 1 2 3; do
  as=system:serviceaccount:tools:robot-$n
  if kubectl auth can-i list services -n tools --as=$as >/dev/null && ! kubectl auth can-i delete services -n tools --as=$as >/dev/null; then
    kubectl set serviceaccount deployment inventory robot-$n -n tools
  fi
done
kubectl rollout status deployment/inventory -n tools --timeout=120s
