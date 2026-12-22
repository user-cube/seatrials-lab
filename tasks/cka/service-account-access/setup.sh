#!/bin/bash
# The namespaces, and an application to update.
set -euo pipefail
kubectl create namespace ci
kubectl create namespace apps
kubectl create deployment web -n apps --image=nginx:alpine
