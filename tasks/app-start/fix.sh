#!/bin/bash
set -euo pipefail
kubectl patch configmap api -n shop --type=merge -p '{"data":{"db_host":"db.shop.svc"}}'
kubectl set resources deployment worker -n shop --requests=memory=128Mi --limits=memory=128Mi
kubectl rollout status deployment/api -n shop --timeout=180s
kubectl rollout status deployment/worker -n shop --timeout=180s
