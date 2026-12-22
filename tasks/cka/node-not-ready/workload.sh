#!/bin/bash
# Runs an application on the worker while the node still works.
set -euo pipefail
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:alpine --replicas=2
kubectl rollout status deployment/web -n shop --timeout=120s
