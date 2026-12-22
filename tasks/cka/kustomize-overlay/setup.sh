#!/bin/bash
# Writes the base in /opt/shop, for the user of the node to work in.
set -euo pipefail
kubectl create namespace production
mkdir -p /opt/shop/base /opt/shop/overlays
cat > /opt/shop/base/kustomization.yaml <<'EOF'
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - deployment.yaml
  - service.yaml
EOF
cat > /opt/shop/base/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  replicas: 1
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: web
          image: nginx:alpine
          ports:
            - containerPort: 80
EOF
cat > /opt/shop/base/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector:
    app: web
  ports:
    - port: 80
EOF
# The check compares the base with this list.
(cd /opt/shop/base && sha256sum kustomization.yaml deployment.yaml service.yaml > /var/lib/seatrials-shop.sha256)
chown -R "$SUDO_USER" /opt/shop
