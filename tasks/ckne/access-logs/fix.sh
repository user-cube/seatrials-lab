#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: telemetry.istio.io/v1
kind: Telemetry
metadata:
  name: errors
  namespace: shop
spec:
  accessLogging:
    - providers:
        - name: envoy
      filter:
        expression: response.code >= 500
EOF
for _ in $(seq 20); do
  kubectl logs -n shop deploy/api -c istio-proxy --tail=100 | grep -oE '"GET /v1/[a-z]+ HTTP/1.1" 500' | head -1 | cut -d' ' -f2 > /opt/path.txt || true
  if [ -s /opt/path.txt ]; then exit 0; fi
  sleep 3
done
echo "no failed request in the log" >&2
exit 1
