#!/bin/bash
# Three applications in shop, a probe in two other namespaces, and a policy that blocks everything.
set -euo pipefail
for ns in shop monitoring other; do kubectl create namespace "$ns"; done
for app in web api db; do
  kubectl create deployment "$app" -n shop --image=nginx:alpine
  kubectl expose deployment "$app" -n shop --port=80
done
kubectl create deployment probe -n monitoring --image=nginx:alpine
kubectl create deployment probe -n other --image=nginx:alpine
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny
  namespace: shop
spec:
  podSelector: {}
  policyTypes: [Ingress]
EOF
for d in shop/web shop/api shop/db monitoring/probe other/probe; do
  kubectl rollout status deployment/"${d#*/}" -n "${d%/*}" --timeout=180s
done
