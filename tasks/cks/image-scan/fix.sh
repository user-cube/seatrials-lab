#!/bin/bash
set -euo pipefail
: > /opt/images.txt
for name in cart mail search stock; do
  image=$(kubectl get deployment $name -n shop -o jsonpath='{.spec.template.spec.containers[0].image}')
  report=$(trivy image --quiet --scanners vuln "$image")
  if grep -q CVE-2022-37434 <<< "$report"; then
    echo "$image" >> /opt/images.txt
    kubectl scale deployment $name -n shop --replicas=0
  fi
done
