#!/bin/bash
# Kyverno.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/kyverno/kyverno/releases/download/v1.20.0/install.yaml
echo "a93cbe980ce77142f6a5b2c0fdee72a2aaa7b1d0434116d2adbed1909dc9483e  $file" | sha256sum -c -
kubectl create -f "$file" > /dev/null
rm "$file"
kubectl rollout status deployment/kyverno-admission-controller -n kyverno --timeout=300s
