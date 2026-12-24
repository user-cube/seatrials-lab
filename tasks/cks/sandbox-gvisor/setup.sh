#!/bin/bash
set -euo pipefail
kubectl create namespace lab
kubectl create deployment plugin -n lab --image=nginx:alpine
kubectl create deployment site -n lab --image=nginx:alpine
kubectl rollout status deployment/plugin -n lab --timeout=120s
kubectl rollout status deployment/site -n lab --timeout=120s
