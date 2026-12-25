#!/bin/bash
set -euo pipefail
sed -i 's/^  memory.available: 90%$/  memory.available: 100Mi/' /var/lib/kubelet/config.yaml
systemctl restart kubelet
