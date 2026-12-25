#!/bin/bash
# The first control plane node. The last line is the command for the second one.
set -euo pipefail
key=$(kubeadm certs certificate-key)
kubeadm init --control-plane-endpoint=k8s-api.lab:6443 --upload-certs --certificate-key="$key" \
  --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16 >&2
home=$(getent passwd "$SUDO_USER" | cut -d: -f6)
install -d -o "$SUDO_USER" "$home/.kube"
install -m 600 -o "$SUDO_USER" /etc/kubernetes/admin.conf "$home/.kube/config"
export KUBECONFIG=/etc/kubernetes/admin.conf
kubectl apply -f "https://raw.githubusercontent.com/projectcalico/calico/${CALICO_VERSION}/manifests/calico.yaml" >&2
echo "$(kubeadm token create --print-join-command) --control-plane --certificate-key $key"
