#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: web
  namespace: front
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: web
  minReplicas: 2
  maxReplicas: 6
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 60
EOF
kubectl wait hpa/web -n front --for=condition=ScalingActive --timeout=120s
kubectl wait deployment/web -n front --for=jsonpath='{.status.readyReplicas}'=2 --timeout=120s
