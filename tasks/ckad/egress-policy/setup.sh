#!/bin/bash
# Three applications in one namespace, and one in another. Everything can connect to everything.
set -euo pipefail
kubectl create namespace store
kubectl create namespace other
for app in store/web store/api store/db other/tools; do
  ns=${app%/*}
  app=${app#*/}
  kubectl create deployment "$app" -n "$ns" --image=nginx:alpine
  kubectl expose deployment "$app" -n "$ns" --port=80
done
for app in store/web store/api store/db other/tools; do
  kubectl rollout status "deployment/${app#*/}" -n "${app%/*}" --timeout=180s
done
