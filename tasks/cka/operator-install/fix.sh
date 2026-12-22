#!/bin/bash
set -euo pipefail
kubectl apply -f /opt/website-operator/crds.yaml
kubectl wait crd/websites.web.example.com --for=condition=Established --timeout=60s
kubectl apply -f /opt/website-operator/operator.yaml
kubectl set env deployment/website-operator -n website-operator WATCH_NAMESPACE=sites
kubectl rollout status deployment/website-operator -n website-operator --timeout=180s
kubectl apply -f - <<'EOF'
apiVersion: web.example.com/v1alpha1
kind: Website
metadata:
  name: docs
  namespace: sites
spec:
  replicas: 3
  page:
    title: Team documentation
EOF
kubectl wait website/docs -n sites --for=jsonpath='{.status.readyReplicas}'=3 --timeout=180s
