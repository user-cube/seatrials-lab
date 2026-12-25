#!/bin/bash
# Takes the cluster away and leaves the programs, so the task starts at kubeadm init.
set -euo pipefail
kubeadm reset -f > /dev/null 2>&1
rm -rf /etc/cni/net.d/* /var/lib/cni/* "$(getent passwd "$SUDO_USER" | cut -d: -f6)/.kube/config"
ip link delete vxlan.calico 2> /dev/null || true
echo '10.110.0.11 k8s-api.lab' >> /etc/hosts
