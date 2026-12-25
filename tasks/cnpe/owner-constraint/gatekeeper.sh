#!/bin/bash
# OPA Gatekeeper, with one replica of each part.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://raw.githubusercontent.com/open-policy-agent/gatekeeper/v3.24.0/deploy/gatekeeper.yaml
echo "1ac4138e0a115f0b72685dd0cc7ff9eed2612bb0880fb5e435a3b73019c1de8b  $file" | sha256sum -c -
sed -i 's/replicas: 3/replicas: 1/; s/--audit-interval=60/--audit-interval=20/; s/memory: 512Mi/memory: 256Mi/' "$file"
kubectl apply --server-side -f "$file" > /dev/null
rm "$file"
kubectl set env deployment/gatekeeper-audit -n gatekeeper-system LAB=1 > /dev/null
for d in gatekeeper-audit gatekeeper-controller-manager; do kubectl rollout status deployment/$d -n gatekeeper-system --timeout=300s; done
