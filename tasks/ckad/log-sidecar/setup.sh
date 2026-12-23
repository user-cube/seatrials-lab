#!/bin/bash
# An application that writes its log only in a file.
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
  namespace: shop
spec:
  selector:
    matchLabels:
      app: orders
  template:
    metadata:
      labels:
        app: orders
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: busybox:1.37
          command:
            - sh
            - -c
            - |
              mkdir -p /var/log/orders
              n=0
              while n=$((n + 1)); do
                echo "$(date +%T) order $n paid" >> /var/log/orders/orders.log
                sleep 2
              done
EOF
kubectl rollout status deployment/orders -n shop --timeout=180s
