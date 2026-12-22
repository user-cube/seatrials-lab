#!/bin/bash
# Two faults: api reads a key that its ConfigMap does not have, and worker needs more memory than its limit.
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: api
  namespace: shop
data:
  database_host: db.shop.svc
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: shop
spec:
  replicas: 2
  selector:
    matchLabels:
      app: api
  template:
    metadata:
      labels:
        app: api
    spec:
      containers:
        - name: api
          image: nginx:alpine
          env:
            - name: DB_HOST
              valueFrom:
                configMapKeyRef:
                  name: api
                  key: db_host
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: worker
  namespace: shop
spec:
  replicas: 1
  selector:
    matchLabels:
      app: worker
  template:
    metadata:
      labels:
        app: worker
    spec:
      containers:
        - name: worker
          image: busybox:1.37
          # dd holds a buffer of 64 MiB in memory.
          command: ["sh", "-c", "echo loading the cache; dd if=/dev/zero of=/dev/null bs=64M count=1; echo ready; sleep infinity"]
          resources:
            requests:
              memory: 32Mi
            limits:
              memory: 32Mi
EOF
# Wait until both faults show.
for _ in $(seq 90); do
  api=$(kubectl get pods -n shop -l app=api -o jsonpath='{.items[*].status.containerStatuses[0].state.waiting.reason}')
  worker=$(kubectl get pods -n shop -l app=worker -o jsonpath='{.items[*].status.containerStatuses[0].lastState.terminated.reason}')
  if [[ $api == *CreateContainerConfigError* && $worker == *OOMKilled* ]]; then exit 0; fi
  sleep 2
done
echo "the faults did not show: api=$api worker=$worker" >&2
exit 1
