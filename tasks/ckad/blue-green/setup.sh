#!/bin/bash
# The Service selects the Pods of the blue version.
set -euo pipefail
kubectl create namespace portal
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-blue
  namespace: portal
spec:
  replicas: 3
  selector:
    matchLabels:
      app: web
      version: blue
  template:
    metadata:
      labels:
        app: web
        version: blue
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
  namespace: portal
spec:
  selector:
    app: web
    version: blue
  ports:
    - port: 80
      targetPort: 80
EOF
kubectl rollout status deployment/web-blue -n portal --timeout=180s
