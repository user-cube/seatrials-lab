#!/bin/bash
# The name of the Deployment comes from the alert, which is on the other node. Here, it comes from what each one runs.
set -euo pipefail
for name in api cache report; do
  job=$(kubectl get deployment $name -n prod -o jsonpath='{.spec.template.spec.containers[0].env[0].value}' | base64 -d)
  if grep -q shadow <<< "$job"; then kubectl scale deployment $name -n prod --replicas=0; fi
done
