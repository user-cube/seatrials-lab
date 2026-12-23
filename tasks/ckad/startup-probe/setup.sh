#!/bin/bash
# The application needs 40 seconds, and its liveness probe gives up after 15.
set -euo pipefail
kubectl create namespace office
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reports
  namespace: office
spec:
  selector:
    matchLabels:
      app: reports
  template:
    metadata:
      labels:
        app: reports
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: reports
          image: busybox:1.37
          command:
            - sh
            - -c
            - echo 'loading the data'; sleep 40; mkdir -p /www; echo ok > /www/healthz; echo 'ready'; exec httpd -f -p 8080 -h /www
          ports:
            - containerPort: 8080
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            periodSeconds: 5
            failureThreshold: 3
EOF
# Wait for the first restart.
for _ in $(seq 60); do
  restarts=$(kubectl get pods -n office -l app=reports -o jsonpath='{.items[*].status.containerStatuses[0].restartCount}')
  if [[ $restarts =~ [1-9] ]]; then exit 0; fi
  sleep 2
done
echo "reports does not restart: $restarts" >&2
exit 1
