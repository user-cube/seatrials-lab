#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: stock
  namespace: shop
spec:
  hosts: [stock]
  http:
    - route:
        - destination:
            host: stock
      timeout: 2s
      retries:
        attempts: 3
        retryOn: 5xx
---
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: stock
  namespace: shop
spec:
  host: stock
  trafficPolicy:
    outlierDetection:
      consecutive5xxErrors: 3
      interval: 10s
      baseEjectionTime: 5m
      maxEjectionPercent: 50
EOF
sleep 5
