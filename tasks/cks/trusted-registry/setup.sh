#!/bin/bash
set -euo pipefail
kubectl create namespace prod
kubectl create namespace dev
kubectl create deployment api -n prod --image=registry.k8s.io/pause:3.10
kubectl create deployment api -n dev --image=nginx:alpine
kubectl rollout status deployment/api -n prod --timeout=120s
kubectl rollout status deployment/api -n dev --timeout=120s
