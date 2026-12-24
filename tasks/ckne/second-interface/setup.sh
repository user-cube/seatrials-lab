#!/bin/bash
# Multus from its manifest, with a fixed version of the image, and two applications.
set -euo pipefail
version=v4.3.2
file=$(mktemp)
curl -fsSL -o "$file" "https://raw.githubusercontent.com/k8snetworkplumbingwg/multus-cni/$version/deployments/multus-daemonset.yml"
echo "801f63ecb8891a24a48116570b843dfdae6472478cf943f57bb620c2f8399a43  $file" | sha256sum -c -
sed "s#multus-cni:snapshot#multus-cni:$version#" "$file" | kubectl apply -f -
rm "$file"
kubectl rollout status daemonset/kube-multus-ds -n kube-system --timeout=180s
kubectl wait crd/network-attachment-definitions.k8s.cni.cncf.io --for=condition=Established --timeout=30s
kubectl create namespace media
kubectl create deployment web -n media --image=nginx:alpine
kubectl expose deployment web -n media --port=80
kubectl create deployment player -n media --image=nginx:alpine
kubectl rollout status deployment/web -n media --timeout=120s
kubectl rollout status deployment/player -n media --timeout=120s
