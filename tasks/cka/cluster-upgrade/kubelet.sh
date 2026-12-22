#!/bin/bash
# Upgrades the kubelet and kubectl of one node.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-mark unhold kubelet kubectl
apt-get install -yq kubelet kubectl
apt-mark hold kubelet kubectl
systemctl daemon-reload
systemctl restart kubelet
