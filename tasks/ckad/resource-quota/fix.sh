#!/bin/bash
set -euo pipefail
kubectl set resources deployment api -n team-a --requests=cpu=100m,memory=128Mi --limits=cpu=200m,memory=256Mi
kubectl rollout status deployment/api -n team-a --timeout=180s
