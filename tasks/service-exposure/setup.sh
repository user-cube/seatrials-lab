#!/bin/bash
# nginx listens on 8080, and the Service web has a wrong selector and a wrong target port.
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: web
  namespace: shop
data:
  default.conf: |
    server {
      listen 8080;
      location / { root /usr/share/nginx/html; }
    }
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 2
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
        tier: front
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - name: http
              containerPort: 8080
          volumeMounts:
            - name: conf
              mountPath: /etc/nginx/conf.d
      volumes:
        - name: conf
          configMap:
            name: web
---
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  selector:
    app: website
  ports:
    - port: 80
      targetPort: 80
EOF
kubectl create deployment client -n shop --image=nginx:alpine
kubectl rollout status deployment/web -n shop --timeout=180s
kubectl rollout status deployment/client -n shop --timeout=180s
