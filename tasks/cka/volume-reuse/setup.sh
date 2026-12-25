#!/bin/bash
# A volume that lost its claim, and an application that waits for a new one.
set -euo pipefail
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata:
  name: ledger-pv
spec:
  capacity:
    storage: 2Gi
  accessModes: [ReadWriteOnce]
  persistentVolumeReclaimPolicy: Retain
  storageClassName: manual
  hostPath:
    path: /srv/ledger
  nodeAffinity:
    required:
      nodeSelectorTerms:
        - matchExpressions:
            - key: kubernetes.io/hostname
              operator: In
              values: [lab-w1]
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: ledger
  namespace: shop
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  resources:
    requests:
      storage: 2Gi
EOF
kubectl wait pvc ledger -n shop --for=jsonpath='{.status.phase}'=Bound --timeout=60s
kubectl delete pvc ledger -n shop --wait=true
kubectl wait pv ledger-pv --for=jsonpath='{.status.phase}'=Released --timeout=60s
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ledger
  namespace: shop
spec:
  selector:
    matchLabels: {app: ledger}
  template:
    metadata:
      labels: {app: ledger}
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          volumeMounts:
            - name: data
              mountPath: /usr/share/nginx/html
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: ledger
EOF
