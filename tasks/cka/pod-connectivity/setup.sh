#!/bin/bash
# One application on each node.
set -euo pipefail
kubectl create namespace shop
for pair in client:lab-cp api:lab-w1; do
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ${pair%:*}
  namespace: shop
spec:
  selector:
    matchLabels: {app: ${pair%:*}}
  template:
    metadata:
      labels: {app: ${pair%:*}}
    spec:
      nodeSelector: {kubernetes.io/hostname: ${pair#*:}}
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          operator: Exists
          effect: NoSchedule
      containers:
        - name: nginx
          image: nginx:alpine
          readinessProbe:
            httpGet: {path: /, port: 80}
EOF
done
kubectl expose deployment api -n shop --port=80
kubectl rollout status deployment/client -n shop --timeout=180s
kubectl rollout status deployment/api -n shop --timeout=180s
