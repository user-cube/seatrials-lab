#!/bin/bash
# New Pods, which wait for a network.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: web
  namespace: shop
spec:
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          effect: NoSchedule
      containers:
        - name: web
          image: nginx:alpine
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
EOF
for _ in $(seq 60); do
  if [ "$(kubectl get nodes --no-headers | grep -c NotReady)" = 2 ]; then exit 0; fi
  sleep 2
done
echo "the nodes are still Ready" >&2
exit 1
