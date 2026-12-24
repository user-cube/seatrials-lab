#!/bin/bash
set -euo pipefail
export KUBECONFIG=/etc/kubernetes/clusters.conf
cilium clustermesh connect --context one --destination-context two
kubectl annotate service web -n shop service.cilium.io/global=true --context one
kubectl annotate service web -n shop service.cilium.io/global=true --context two
