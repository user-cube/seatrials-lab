#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: billing
  namespace: shop
spec:
  hosts: [billing.internal]
  exportTo: ["."]
  location: MESH_EXTERNAL
  resolution: STATIC
  ports:
    - number: 80
      name: http
      protocol: HTTP
      targetPort: 9000
  endpoints:
    - address: 10.110.0.11
    - address: 10.110.0.12
EOF
sleep 5
