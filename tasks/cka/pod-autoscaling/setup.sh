#!/bin/bash
# The metrics-server, and an application with CPU requests and one replica.
set -euo pipefail
version=v0.9.2
curl -fsSL "https://github.com/kubernetes-sigs/metrics-server/releases/download/$version/components.yaml" |
  sed 's/--kubelet-preferred-address-types=.*/--kubelet-preferred-address-types=InternalIP\n        - --kubelet-insecure-tls/' |
  kubectl apply -f -
kubectl create namespace front
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: front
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
        - name: nginx
          image: nginx:alpine
          resources:
            requests:
              cpu: 50m
              memory: 32Mi
EOF
kubectl rollout status deployment/web -n front --timeout=180s
kubectl rollout status deployment/metrics-server -n kube-system --timeout=180s
for _ in $(seq 40); do
  if [ -n "$(kubectl top pods -n front --no-headers 2>/dev/null)" ]; then exit 0; fi
  sleep 3
done
echo "the Metrics API does not answer" >&2
exit 1
