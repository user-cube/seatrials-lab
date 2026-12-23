#!/bin/bash
# An application without requests and limits.
set -euo pipefail
kubectl create namespace dev
kubectl create deployment web -n dev --image=nginx:alpine --replicas=2
kubectl rollout status deployment/web -n dev --timeout=180s
