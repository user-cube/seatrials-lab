#!/bin/bash
set -euo pipefail
kubectl patch service web -n shop --type=merge -p '{"spec":{"selector":{"app":"web"},"ports":[{"port":80,"targetPort":"http"}]}}'
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web-public
  namespace: shop
spec:
  type: NodePort
  selector:
    app: web
  ports:
    - port: 80
      targetPort: http
      nodePort: 30080
EOF
