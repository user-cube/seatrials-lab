#!/bin/bash
set -euo pipefail
kubectl scale deployment web -n shop --replicas=3
kubectl rollout status deployment/web -n shop --timeout=180s
