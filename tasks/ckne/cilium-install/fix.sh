#!/bin/bash
set -euo pipefail
cilium install --version 1.20.6 --set ipam.mode=kubernetes
cilium status --wait --wait-duration 4m > /dev/null
kubectl rollout status daemonset/web -n shop --timeout=120s
