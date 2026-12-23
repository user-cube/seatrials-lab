#!/bin/bash
# The Service selects the Pods by two labels, and one of them is only for the current version.
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 5
  selector:
    matchLabels:
      app: web
      track: stable
  template:
    metadata:
      labels:
        app: web
        track: stable
    spec:
      containers:
        - name: nginx
          image: nginx:stable-alpine
          ports:
            - containerPort: 80
---
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  selector:
    app: web
    track: stable
  ports:
    - port: 80
      targetPort: 80
EOF
kubectl rollout status deployment/web -n shop --timeout=180s
