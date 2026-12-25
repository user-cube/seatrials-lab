#!/bin/bash
set -euo pipefail
kubectl set resources deployment report -n batch --requests=cpu=50m
kubectl rollout status deployment/report -n batch --timeout=180s
kubectl rollout status deployment/checkout -n shop --timeout=180s
