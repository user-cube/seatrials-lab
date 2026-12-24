#!/bin/bash
# The account gets permissions in two places: a ClusterRoleBinding with its name, and a RoleBinding for the
# group of all the ServiceAccounts of its namespace.
set -euo pipefail
kubectl create namespace ci
kubectl create namespace shop
kubectl create serviceaccount deployer -n ci
kubectl create deployment web -n shop --image=nginx:alpine
kubectl create clusterrolebinding pipelines --clusterrole=cluster-admin --serviceaccount=ci:deployer
kubectl create rolebinding team -n shop --clusterrole=edit --group=system:serviceaccounts:ci
kubectl rollout status deployment/web -n shop --timeout=120s
