#!/bin/bash
# Waits for the first alert with the name of the Pod.
set -uo pipefail
for _ in $(seq 40); do
  if journalctl -u falco-modern-bpf --no-pager -o cat | grep 'file=/etc/shadow' | grep 'k8s_ns_name=prod' > /dev/null; then exit 0; fi
  sleep 2
done
echo "Falco does not show the alert" >&2
exit 1
