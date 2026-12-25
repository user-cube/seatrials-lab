#!/bin/bash
# Cilium with Hubble, in the place of Calico. With the address of the API server, it does not wait for kube-proxy when the nodes start again.
set -euo pipefail
cilium install --version 1.20.6 \
  --set k8sServiceHost="$API" --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=kubernetes
cilium status --wait --wait-duration 6m > /dev/null
