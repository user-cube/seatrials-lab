#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: gvisor
handler: runsc
EOF
kubectl patch deployment plugin -n lab -p '{"spec": {"template": {"spec": {"runtimeClassName": "gvisor"}}}}'
kubectl rollout status deployment/plugin -n lab --timeout=120s
