#!/bin/bash
set -euo pipefail
for image in $(kubectl get deployment tools -n build -o jsonpath='{.spec.template.spec.containers[*].image}'); do
  bom generate --image "docker.io/library/$image" --format json --output /tmp/sbom.json
  if jq -e 'any(.packages[]; .name == "libcrypto3" and .versionInfo == "3.3.3-r0")' /tmp/sbom.json > /dev/null; then
    mv /tmp/sbom.json /opt/sbom.json
    new=$(kubectl get deployment tools -n build -o json | jq --arg image "$image" 'del(.spec.template.spec.containers[] | select(.image == $image))')
  fi
done
kubectl replace -f - <<< "$new"
kubectl rollout status deployment/tools -n build --timeout=120s
