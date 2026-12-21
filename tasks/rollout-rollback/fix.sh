#!/bin/bash
set -euo pipefail
kubectl rollout undo deployment/web -n shop
kubectl patch deployment web -n shop --type=merge -p '{"spec":{"strategy":{"rollingUpdate":{"maxUnavailable":0,"maxSurge":1}}}}'
kubectl rollout status deployment/web -n shop --timeout=180s
