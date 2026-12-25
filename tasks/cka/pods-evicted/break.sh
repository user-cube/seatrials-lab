#!/bin/bash
# The kubelet must keep almost all the memory free, so it always sees too little.
set -euo pipefail
file=/var/lib/kubelet/config.yaml
if grep -q '^evictionHard' $file; then echo "the kubelet already has evictionHard" >&2; exit 1; fi
cat >> $file <<'EOF'
evictionHard:
  imagefs.available: 15%
  memory.available: 90%
  nodefs.available: 10%
  nodefs.inodesFree: 5%
EOF
systemctl restart kubelet
