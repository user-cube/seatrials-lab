#!/bin/bash
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: web
  namespace: shop
  labels:
    app: web
spec:
  nodeName: lab-cp
  containers:
    - name: web
      image: nginx:alpine
---
apiVersion: v1
kind: Pod
metadata:
  name: client
  namespace: shop
spec:
  nodeName: lab-w1
  containers:
    - name: client
      image: nginx:alpine
EOF
kubectl expose pod web -n shop --port=80
kubectl wait pod/web pod/client -n shop --for=condition=Ready --timeout=120s
