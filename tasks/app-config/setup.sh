#!/bin/bash
# A ConfigMap, and a Deployment that does not use it yet.
set -euo pipefail
kubectl create namespace shop
kubectl create configmap api-config -n shop --from-literal=mode=production --from-literal=region=eu
kubectl create deployment api -n shop --image=nginx:alpine --replicas=2
kubectl rollout status deployment/api -n shop --timeout=180s
