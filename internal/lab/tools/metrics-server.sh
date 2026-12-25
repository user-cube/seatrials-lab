#!/bin/bash
# The metrics-server. It does not check the certificates of the kubelets, which kubeadm does not sign.
set -euo pipefail
version=v0.9.2
curl -fsSL "https://github.com/kubernetes-sigs/metrics-server/releases/download/$version/components.yaml" |
  sed 's/^\( *\)- --metric-resolution=.*/&\n\1- --kubelet-insecure-tls/' > /tmp/metrics-server.yaml
grep -q -- --kubelet-insecure-tls /tmp/metrics-server.yaml
kubectl apply -f /tmp/metrics-server.yaml
rm /tmp/metrics-server.yaml
