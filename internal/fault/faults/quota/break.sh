#!/bin/bash
set -euo pipefail
kubectl wait --for=delete namespace/tidepool --timeout=120s > /dev/null 2>&1 || true
kubectl create namespace tidepool
kubectl create quota team-limits -n tidepool --hard=requests.cpu=1,requests.memory=1Gi
app_pods
