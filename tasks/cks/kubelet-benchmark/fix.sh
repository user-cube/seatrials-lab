#!/bin/bash
set -euo pipefail
file=/var/lib/kubelet/config.yaml
sed -i '/^  anonymous:/{n;s/true/false/}; s/^  mode: AlwaysAllow/  mode: Webhook/; /^readOnlyPort:/d' $file
chmod 600 $file
systemctl restart kubelet
for _ in $(seq 30); do
  if [ "$(curl -sk -o /dev/null -w '%{http_code}' https://127.0.0.1:10250/pods)" = 401 ]; then exit 0; fi
  sleep 2
done
exit 1
