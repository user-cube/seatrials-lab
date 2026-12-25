#!/bin/bash
set -euo pipefail
edit /etc/default/kubelet 's/ --max-pod=110//'
systemctl reset-failed kubelet || true
systemctl restart kubelet
