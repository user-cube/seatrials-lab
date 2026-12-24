#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: telemetry.istio.io/v1
kind: Telemetry
metadata:
  name: tracing
  namespace: shop
spec:
  tracing:
    - providers:
        - name: jaeger
      randomSamplingPercentage: 100
EOF
sleep 5
ip=$(kubectl get service web -n shop -o jsonpath='{.spec.clusterIP}')
for _ in 1 2 3; do curl -s "http://$ip:8080"; done
sleep 8
traces | awk '$4 == "answers" && $3 != "web.shop" && $1 > 300 { sub(".shop", "", $3); print $3; exit }' > /opt/slow.txt
[ -s /opt/slow.txt ]
