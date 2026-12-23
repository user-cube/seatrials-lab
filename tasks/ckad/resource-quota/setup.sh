#!/bin/bash
# The quota has requests and limits, so it refuses the Pods that have none.
set -euo pipefail
kubectl create namespace team-a
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: team-a
  namespace: team-a
spec:
  hard:
    requests.cpu: 300m
    requests.memory: 384Mi
    limits.cpu: 600m
    limits.memory: 768Mi
EOF
# The controller has to count the quota before it can refuse a Pod.
kubectl wait resourcequota/team-a -n team-a --for=jsonpath='{.status.used.limits\.cpu}'=0 --timeout=60s
kubectl create deployment api -n team-a --image=nginx:alpine --replicas=3
# Wait until the quota refuses the first Pod.
for _ in $(seq 30); do
  if kubectl get events -n team-a -o jsonpath='{.items[*].message}' | grep 'failed quota' > /dev/null; then exit 0; fi
  sleep 2
done
echo "the quota does not refuse the Pods" >&2
exit 1
