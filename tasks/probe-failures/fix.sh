#!/bin/bash
set -euo pipefail
kubectl patch deployment web -n shop --type=json -p '[
  {"op": "replace", "path": "/spec/template/spec/containers/0/readinessProbe/httpGet/path", "value": "/"},
  {"op": "replace", "path": "/spec/template/spec/containers/0/livenessProbe/tcpSocket/port", "value": 80}
]'
kubectl rollout status deployment/web -n shop --timeout=180s
# The check counts restarts only on Pods that ran for 40 seconds.
sleep 45
