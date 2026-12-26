#!/bin/bash
# Kyverno, with only the three controllers that this task needs.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/kyverno/kyverno/releases/download/v1.20.0/install.yaml
echo "a93cbe980ce77142f6a5b2c0fdee72a2aaa7b1d0434116d2adbed1909dc9483e  $file" | sha256sum -c -
kubectl create -f "$file" > /dev/null
rm "$file"
kubectl scale deployment/kyverno-cleanup-controller -n kyverno --replicas=0
# The reports of what already runs come every 30 seconds, and not every hour.
kubectl patch deployment kyverno-reports-controller -n kyverno --type json -p '[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--backgroundScanInterval=30s"}]'
for d in kyverno-admission-controller kyverno-background-controller kyverno-reports-controller; do kubectl rollout status deployment/$d -n kyverno --timeout=300s; done
