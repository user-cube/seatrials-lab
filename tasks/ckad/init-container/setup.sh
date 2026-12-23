#!/bin/bash
# Two Pods of nginx with the page of the image.
set -euo pipefail
kubectl create namespace web
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: site
  namespace: web
spec:
  replicas: 2
  selector:
    matchLabels:
      app: site
  template:
    metadata:
      labels:
        app: site
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
EOF
kubectl rollout status deployment/site -n web --timeout=180s
