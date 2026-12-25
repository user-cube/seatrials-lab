#!/bin/bash
set -euo pipefail
helm install csi-driver-nfs csi-driver-nfs --repo https://raw.githubusercontent.com/kubernetes-csi/csi-driver-nfs/master/charts --version 4.13.6 --namespace kube-system
kubectl apply -f - <<'EOF'
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: shared
provisioner: nfs.csi.k8s.io
parameters:
  server: 10.110.0.11
  share: /srv/nfs
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: reports
  namespace: web
spec:
  accessModes: [ReadWriteMany]
  storageClassName: shared
  resources:
    requests:
      storage: 1Gi
EOF
kubectl rollout status deployment/reports -n web --timeout=300s
