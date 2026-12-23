#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-canary
  namespace: shop
spec:
  replicas: 1
  selector:
    matchLabels:
      app: web
      track: canary
  template:
    metadata:
      labels:
        app: web
        track: canary
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
EOF
kubectl scale deployment web -n shop --replicas=4
kubectl patch service web -n shop --type=json -p '[{"op":"remove","path":"/spec/selector/track"}]'
kubectl rollout status deployment/web-canary -n shop --timeout=180s
