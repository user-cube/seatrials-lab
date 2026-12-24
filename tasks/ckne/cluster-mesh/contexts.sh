#!/bin/bash
# A kubeconfig with the contexts `one` and `two`, for the user and for the checks.
# admin.conf stays as it is, because the lab copies it to the computer of the user.
set -euo pipefail
token=$(sha256sum /etc/kubernetes/pki/ca.crt | cut -c1-22)
ca=$(mktemp)
curl -fsSk https://10.110.0.12:6443/api/v1/namespaces/kube-public/configmaps/cluster-info |
  jq -r .data.kubeconfig | yq '.clusters[0].cluster["certificate-authority-data"]' | base64 -d > "$ca"
export KUBECONFIG=/etc/kubernetes/clusters.conf
install -m 600 /etc/kubernetes/admin.conf $KUBECONFIG
yq -i '.clusters[0].name = "one" | .contexts[0].name = "one" | .contexts[0].context.cluster = "one" | .["current-context"] = "one"' $KUBECONFIG
kubectl config set-cluster two --server=https://10.110.0.12:6443 --certificate-authority="$ca" --embed-certs
kubectl config set-credentials two --token="${token:0:6}.${token:6:16}"
kubectl config set-context two --cluster=two --user=two
rm "$ca"
# This way, the file keeps its owner.
find /home -path '*/.kube/config' | while read -r file; do cat $KUBECONFIG > "$file"; done
kubectl get nodes --context two
