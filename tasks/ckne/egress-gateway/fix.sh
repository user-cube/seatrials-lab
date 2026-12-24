#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2
kind: CiliumEgressGatewayPolicy
metadata:
  name: billing
spec:
  selectors:
    - podSelector:
        matchLabels:
          io.kubernetes.pod.namespace: bank
          app: billing
  destinationCIDRs:
    - 172.30.0.0/24
  egressGateway:
    nodeSelector:
      matchLabels:
        kubernetes.io/hostname: lab-w1
    egressIP: 10.110.0.50
EOF
