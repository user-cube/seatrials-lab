#!/bin/bash
set -euo pipefail
kubectl create namespace apps
kubectl create deployment viewer -n apps --image=busybox:1.37 -- sh -c 'while true; do date; sleep 5; done'
kubectl rollout status deployment/viewer -n apps --timeout=120s
