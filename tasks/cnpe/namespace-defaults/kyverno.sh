#!/bin/bash
# Kyverno, with only the two controllers that this task needs.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/kyverno/kyverno/releases/download/v1.20.0/install.yaml
echo "a93cbe980ce77142f6a5b2c0fdee72a2aaa7b1d0434116d2adbed1909dc9483e  $file" | sha256sum -c -
kubectl create -f "$file" > /dev/null
rm "$file"
kubectl scale deployment/kyverno-cleanup-controller deployment/kyverno-reports-controller -n kyverno --replicas=0
for d in kyverno-admission-controller kyverno-background-controller; do kubectl rollout status deployment/$d -n kyverno --timeout=300s; done
