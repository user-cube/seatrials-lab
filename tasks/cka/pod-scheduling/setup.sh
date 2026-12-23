#!/bin/bash
# lab-w1 is reserved with a taint, and the Deployment has no toleration and asks for too much CPU.
set -euo pipefail
kubectl label node lab-w1 workload=reports
kubectl taint node lab-w1 dedicated=reports:NoSchedule
kubectl create namespace batch
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: report
  namespace: batch
spec:
  replicas: 2
  selector:
    matchLabels:
      app: report
  template:
    metadata:
      labels:
        app: report
    spec:
      nodeSelector:
        workload: reports
      containers:
        - name: report
          image: nginx:alpine
          resources:
            requests:
              cpu: "4"
              memory: 256Mi
EOF
sleep 5
[ "$(kubectl get pods -n batch -l app=report --field-selector status.phase=Pending -o name | wc -l)" = 2 ]
