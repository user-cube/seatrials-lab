#!/bin/bash
# Creates the control plane and prints the join command as the last line.
set -euo pipefail
kubeadm init --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16 >&2

# kubectl for the normal user of the VM
home=$(getent passwd "$SUDO_USER" | cut -d: -f6)
install -d -o "$SUDO_USER" "$home/.kube"
install -m 600 -o "$SUDO_USER" /etc/kubernetes/admin.conf "$home/.kube/config"

export KUBECONFIG=/etc/kubernetes/admin.conf
curl -fsSL "https://raw.githubusercontent.com/projectcalico/calico/${CALICO_VERSION}/manifests/calico.yaml" -o /tmp/calico.yaml
kubectl apply -f /tmp/calico.yaml >&2
rm /tmp/calico.yaml
kubeadm token create --print-join-command
