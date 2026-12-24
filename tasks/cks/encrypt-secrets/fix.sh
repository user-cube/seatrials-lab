#!/bin/bash
set -euo pipefail
file=/etc/kubernetes/enc/config.yaml
new=$(yq '.resources[0].providers |= reverse' $file)
echo "$new" > $file
manifest=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed 's#^    - --allow-privileged=true#    - --encryption-provider-config=/etc/kubernetes/enc/config.yaml\n&#' $manifest)
grep -q encryption-provider-config <<< "$new"
echo "$new" > $manifest
for _ in $(seq 60); do
  if pgrep -af kube-apiserver | grep encryption-provider-config > /dev/null &&
    [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ]; then break; fi
  sleep 2
done
kubectl get secrets -A -o json | kubectl replace -f -
