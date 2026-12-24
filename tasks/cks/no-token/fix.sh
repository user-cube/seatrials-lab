#!/bin/bash
set -euo pipefail
kubectl patch serviceaccount default -n front -p '{"automountServiceAccountToken": false}'
kubectl patch deployment cache -n front -p '{"spec": {"template": {"spec": {"automountServiceAccountToken": false}}}}'
kubectl rollout restart deployment web -n front
kubectl rollout status deployment/web -n front --timeout=120s
kubectl rollout status deployment/cache -n front --timeout=120s
for _ in $(seq 30); do
  if [ "$(kubectl get pods -n front --no-headers | wc -l)" = 3 ]; then exit 0; fi
  sleep 2
done
