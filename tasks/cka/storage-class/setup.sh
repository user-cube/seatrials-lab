#!/bin/bash
# The provisioner, with its own class as the default one.
set -euo pipefail
kubectl apply -f https://raw.githubusercontent.com/rancher/local-path-provisioner/v0.0.39/deploy/local-path-storage.yaml
kubectl annotate storageclass local-path storageclass.kubernetes.io/is-default-class=true --overwrite
kubectl rollout status deployment/local-path-provisioner -n local-path-storage --timeout=180s
