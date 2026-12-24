#!/bin/bash
set -euo pipefail
kubectl delete clusterrolebinding monitoring
kubectl create clusterrolebinding monitoring --clusterrole=view --serviceaccount=monitoring:agent
file=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed 's/--enable-admission-plugins=NamespaceLifecycle/--enable-admission-plugins=NodeRestriction/' $file)
echo "$new" > $file
for _ in $(seq 60); do
  if pgrep -af kube-apiserver | grep plugins=NodeRestriction > /dev/null &&
    [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ]; then exit 0; fi
  sleep 2
done
exit 1
