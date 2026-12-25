#!/bin/bash
# The class that runs a Pod with gVisor.
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: gvisor
handler: runsc
EOF
