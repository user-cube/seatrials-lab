#!/bin/bash
set -euo pipefail
kubectl create secret generic api-secret -n shop --from-literal=token=s3a-trials-42
kubectl patch deployment api -n shop --type=strategic -p '{
  "spec":{"template":{"spec":{
    "volumes":[{"name":"token","secret":{"secretName":"api-secret","items":[{"key":"token","path":"token"}]}}],
    "containers":[{"name":"nginx",
      "env":[{"name":"MODE","valueFrom":{"configMapKeyRef":{"name":"api-config","key":"mode"}}}],
      "volumeMounts":[{"name":"token","mountPath":"/etc/api","readOnly":true}]}]
  }}}}'
kubectl rollout status deployment/api -n shop --timeout=180s
