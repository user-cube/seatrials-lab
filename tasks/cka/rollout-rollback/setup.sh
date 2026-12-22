#!/bin/bash
# A working Deployment, then an update to an image that does not exist.
set -euo pipefail
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:stable-alpine --replicas=3
kubectl rollout status deployment/web -n shop --timeout=180s
kubectl set image deployment/web -n shop nginx=nginx:stable-alpine-fast
for _ in $(seq 60); do
  reason=$(kubectl get pods -n shop -o jsonpath='{.items[*].status.containerStatuses[*].state.waiting.reason}')
  case "$reason" in *ImagePull*|*ErrImage*) exit 0 ;; esac
  sleep 2
done
echo "the update did not fail" >&2
exit 1
