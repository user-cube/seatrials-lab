#!/bin/bash
set -euo pipefail
kubectl debug -n ops tracker --image=busybox:1.37 --target=tracker --container=look -- cat /proc/1/root/data/ticket
for _ in $(seq 30); do
  ticket=$(kubectl logs -n ops tracker -c look 2>/dev/null | grep -xE '[0-9]+') || true
  if [ -n "$ticket" ]; then echo "$ticket" > /opt/ticket.txt; exit 0; fi
  sleep 2
done
echo "the debug container printed no number" >&2
exit 1
