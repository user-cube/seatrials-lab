#!/bin/bash
set -euo pipefail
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
          startupProbe:
            httpGet:
              path: /healthz
              port: 8080
            periodSeconds: 5
            failureThreshold: 24
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            periodSeconds: 5
            failureThreshold: 3
EOF
kubectl rollout status deployment/reports -n office --timeout=180s
