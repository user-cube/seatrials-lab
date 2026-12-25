#!/bin/bash
# A default StorageClass, with volumes on the disk of the nodes.
set -euo pipefail
kubectl apply -f https://raw.githubusercontent.com/rancher/local-path-provisioner/v0.0.39/deploy/local-path-storage.yaml
kubectl annotate storageclass local-path storageclass.kubernetes.io/is-default-class=true --overwrite
