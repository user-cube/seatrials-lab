#!/bin/bash
# An application that runs as root, and stops when it can not write in /tmp.
set -euo pipefail
kubectl create namespace secure
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: clock
  namespace: secure
spec:
  selector:
    matchLabels:
      app: clock
  template:
    metadata:
      labels:
        app: clock
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: clock
          image: busybox:1.37
          command: ["sh", "-c", "while date > /tmp/time; do sleep 2; done; exit 1"]
EOF
kubectl rollout status deployment/clock -n secure --timeout=180s
