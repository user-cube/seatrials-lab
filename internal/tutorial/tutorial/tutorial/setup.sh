#!/bin/bash
set -euo pipefail
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:alpine
kubectl rollout status deployment/web -n shop --timeout=180s
