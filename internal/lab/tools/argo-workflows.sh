#!/bin/bash
# Argo Workflows with its page, in the port 30746 of every node. The workflows of the namespace argo can write their results.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/argoproj/argo-workflows/releases/download/v4.1.8/install.yaml
echo "9c5b1ce5868c986f224f2e0954084fd61aad1601ee80e917ed18071b3eb6afce  $file" | sha256sum -c -
kubectl create namespace argo
kubectl apply --server-side -n argo -f "$file" > /dev/null
rm "$file"
# The page asks for no password: this is a lab on your computer.
kubectl patch deployment argo-server -n argo --type json -p '[{"op":"replace","path":"/spec/template/spec/containers/0/args","value":["server","--auth-mode=server"]}]'
kubectl patch service argo-server -n argo -p '{"spec":{"type":"NodePort","ports":[{"port":2746,"nodePort":30746}]}}'
kubectl create role workflow -n argo --verb=create,patch --resource=workflowtaskresults.argoproj.io
kubectl create rolebinding workflow -n argo --role=workflow --serviceaccount=argo:default
kubectl rollout status deployment/argo-server -n argo --timeout=300s
