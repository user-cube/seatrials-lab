#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2alpha1
kind: CiliumPodIPPool
metadata:
  name: partners
spec:
  ipv4:
    cidrs:
      - 10.60.0.0/24
    maskSize: 27
EOF
kubectl annotate namespace billing ipam.cilium.io/ip-pool=partners
kubectl rollout restart deployment/ledger -n billing
kubectl rollout status deployment/ledger -n billing --timeout=120s
