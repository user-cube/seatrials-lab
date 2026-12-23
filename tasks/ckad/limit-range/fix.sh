#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: LimitRange
metadata:
  name: defaults
  namespace: dev
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: 50m
        memory: 64Mi
      default:
        cpu: 100m
        memory: 128Mi
      max:
        memory: 256Mi
EOF
kubectl rollout restart deployment/web -n dev
kubectl rollout status deployment/web -n dev --timeout=180s
