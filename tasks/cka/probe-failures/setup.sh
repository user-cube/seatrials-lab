#!/bin/bash
# Two faults: the readiness probe asks for a page that does not exist, and the liveness probe checks a port where nothing listens.
set -euo pipefail
kubectl create namespace shop
kubectl create deployment client -n shop --image=nginx:alpine
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 2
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
          readinessProbe:
            httpGet:
              path: /healthz
              port: 80
            periodSeconds: 5
          livenessProbe:
            tcpSocket:
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
            failureThreshold: 3
---
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  selector:
    app: web
  ports:
    - port: 80
      targetPort: 80
EOF
kubectl rollout status deployment/client -n shop --timeout=180s
# Wait until the Pods of web restart.
for _ in $(seq 90); do
  restarts=$(kubectl get pods -n shop -l app=web -o jsonpath='{.items[*].status.containerStatuses[0].restartCount}')
  if [[ $restarts =~ [1-9] ]]; then exit 0; fi
  sleep 2
done
echo "the Pods of web do not restart: $restarts" >&2
exit 1
