#!/bin/bash
set -euo pipefail
kubectl patch deployment clock -n secure --type=strategic -p '{
  "spec":{"template":{"spec":{
    "volumes":[{"name":"tmp","emptyDir":{}}],
    "containers":[{"name":"clock",
      "securityContext":{"runAsUser":1000,"allowPrivilegeEscalation":false,"readOnlyRootFilesystem":true,"capabilities":{"drop":["ALL"]}},
      "volumeMounts":[{"name":"tmp","mountPath":"/tmp"}]}]
  }}}}'
kubectl rollout status deployment/clock -n secure --timeout=180s
