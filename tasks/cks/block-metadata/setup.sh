#!/bin/bash
set -euo pipefail
kubectl create namespace cloud
kubectl create namespace data
for app in cloud/web cloud/worker data/api; do
  kubectl create deployment "${app#*/}" -n "${app%/*}" --image=nginx:alpine
  kubectl expose deployment "${app#*/}" -n "${app%/*}" --port=80
done
for app in cloud/web cloud/worker data/api; do
  kubectl rollout status "deployment/${app#*/}" -n "${app%/*}" --timeout=120s
done
kubectl exec -n cloud deploy/web -- wget -qO- -T 5 169.254.169.254/latest/meta-data/role
