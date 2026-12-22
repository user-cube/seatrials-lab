#!/bin/bash
set -euo pipefail
mkdir -p /opt/shop/overlays/production
cat > /opt/shop/overlays/production/kustomization.yaml <<'EOF'
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: production
resources:
  - ../../base
replicas:
  - name: web
    count: 3
images:
  - name: nginx
    newTag: stable-alpine
EOF
kubectl apply -k /opt/shop/overlays/production
kubectl rollout status deployment/web -n production --timeout=180s
