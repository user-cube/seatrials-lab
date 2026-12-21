#!/bin/bash
# Second fault: the API server looks for etcd on a wrong port.
set -euo pipefail
file=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed 's#--etcd-servers=https://127.0.0.1:2379#--etcd-servers=https://127.0.0.1:2389#' $file)
grep -q -- ':2389' <<< "$new"
echo "$new" > $file
down=0
for _ in $(seq 90); do
  if kubectl get --raw /readyz > /dev/null 2>&1; then down=0; else down=$((down + 1)); fi
  if [ $down = 5 ]; then exit 0; fi
  sleep 1
done
echo "the API server still answers" >&2
exit 1
