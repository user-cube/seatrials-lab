#!/bin/bash
set -euo pipefail
kubectl delete pvc site -n web --wait=true
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: site
  namespace: web
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  resources:
    requests:
      storage: 1Gi
---
apiVersion: v1
kind: Pod
metadata:
  name: site
  namespace: web
spec:
  containers:
    - name: nginx
      image: nginx:alpine
      volumeMounts:
        - name: site
          mountPath: /usr/share/nginx/html
  volumes:
    - name: site
      persistentVolumeClaim:
        claimName: site
EOF
kubectl wait pod site -n web --for=condition=Ready --timeout=180s
