#!/bin/bash
# A volume, and a claim that asks for more space and another class than the volume has.
set -euo pipefail
kubectl create namespace web
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata:
  name: site-pv
spec:
  capacity:
    storage: 1Gi
  accessModes: [ReadWriteOnce]
  persistentVolumeReclaimPolicy: Retain
  storageClassName: manual
  hostPath:
    path: /srv/site
  nodeAffinity:
    required:
      nodeSelectorTerms:
        - matchExpressions:
            - key: kubernetes.io/hostname
              operator: In
              values: [cka-w1]
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: site
  namespace: web
spec:
  accessModes: [ReadWriteMany]
  storageClassName: fast
  resources:
    requests:
      storage: 2Gi
EOF
sleep 3
[ "$(kubectl get pvc site -n web -o jsonpath='{.status.phase}')" = Pending ]
