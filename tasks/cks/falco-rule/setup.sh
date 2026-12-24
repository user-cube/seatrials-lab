#!/bin/bash
set -euo pipefail
kubectl create deployment shop --image=alpine:3.22.1 --dry-run=client -o json -- sleep infinity |
  jq '.spec.template.spec.containers[0].name = "shop"' | kubectl apply -f -
kubectl rollout status deployment/shop --timeout=120s
