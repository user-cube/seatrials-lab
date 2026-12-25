#!/bin/bash
set -euo pipefail
edit /etc/default/kubelet 's/^KUBELET_EXTRA_ARGS=.*/& --max-pod=110/'
systemctl restart kubelet
