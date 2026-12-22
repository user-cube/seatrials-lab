#!/bin/bash
set -euo pipefail
helm upgrade portal podinfo --repo https://stefanprodan.github.io/podinfo --version 6.17.0 \
  --namespace web --reset-then-reuse-values --set replicaCount=2
kubectl rollout status deployment/portal-podinfo -n web --timeout=180s
