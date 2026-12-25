#!/bin/bash
set -euo pipefail
kubectl patch daemonset kube-proxy -n kube-system --type=merge -p '{"spec":{"template":{"spec":{"nodeSelector":{"kubernetes.io/os":"linux"}}}}}'
kubectl rollout status daemonset/kube-proxy -n kube-system --timeout=120s
