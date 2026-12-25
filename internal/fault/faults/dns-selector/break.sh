#!/bin/bash
set -euo pipefail
app
app_ready
kubectl patch service kube-dns -n kube-system --type=merge -p '{"spec":{"selector":{"k8s-app":"coredns"}}}'
