#!/bin/bash
# Cilium next to kube-proxy, and an application with a NodePort.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
cilium install --version 1.20.6 --set operator.replicas=1 --set ipam.mode=kubernetes
cilium status --wait --wait-duration 4m > /dev/null
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:alpine
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  type: NodePort
  selector:
    app: web
  ports:
    - port: 80
      nodePort: 30080
EOF
kubectl rollout status deployment/web -n shop --timeout=120s
kubectl rollout status deployment/coredns -n kube-system --timeout=120s
