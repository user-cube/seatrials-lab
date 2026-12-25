#!/bin/bash
set -euo pipefail
edit /etc/kubernetes/manifests/kube-controller-manager.yaml 's/,-replicaset-controller$//'
