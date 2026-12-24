#!/bin/bash
set -euo pipefail
kubectl create namespace batch
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: worker
  namespace: batch
spec:
  selector:
    matchLabels:
      app: worker
  template:
    metadata:
      labels:
        app: worker
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: busybox:1.37
          command: [sh, -c, "while true; do date; sleep 5; done"]
        - name: helper
          image: busybox:1.37
          command: [sh, -c, "while true; do uptime; sleep 5; done"]
EOF
kubectl rollout status deployment/worker -n batch --timeout=120s
