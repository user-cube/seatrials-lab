#!/bin/bash
# The binding of the monitoring also has the group of the requests without a credential, and the API server
# runs without NodeRestriction.
set -euo pipefail
kubectl create namespace monitoring
kubectl create serviceaccount agent -n monitoring
kubectl create clusterrolebinding monitoring --clusterrole=view --serviceaccount=monitoring:agent --group=system:unauthenticated
file=/etc/kubernetes/manifests/kube-apiserver.yaml
# NamespaceLifecycle is always on, so the flag does nothing now.
new=$(sed 's/--enable-admission-plugins=NodeRestriction/--enable-admission-plugins=NamespaceLifecycle/' $file)
grep -q 'plugins=NamespaceLifecycle' <<< "$new"
echo "$new" > $file
for _ in $(seq 60); do
  if pgrep -af kube-apiserver | grep plugins=NamespaceLifecycle > /dev/null &&
    [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ] &&
    [ "$(curl -sk -m 5 -o /dev/null -w '%{http_code}' https://lab-cp:6443/api/v1/pods)" = 200 ]; then exit 0; fi
  sleep 2
done
echo "the API server did not start again" >&2
exit 1
