#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: ledger
  namespace: bank
spec:
  selector:
    matchLabels:
      app: ledger
  action: ALLOW
  rules:
    - from:
        - source:
            principals: [cluster.local/ns/bank/sa/web]
      to:
        - operation:
            methods: [GET]
EOF
