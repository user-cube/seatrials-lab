#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-green
  namespace: portal
spec:
  replicas: 3
  selector:
    matchLabels:
      app: web
      version: green
  template:
    metadata:
      labels:
        app: web
        version: green
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
EOF
kubectl rollout status deployment/web-green -n portal --timeout=180s
kubectl set selector service web -n portal app=web,version=green
