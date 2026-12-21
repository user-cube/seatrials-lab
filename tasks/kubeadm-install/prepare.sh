#!/bin/bash
# Prepares one node: kernel settings, containerd, kubeadm, kubelet and kubectl.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive

printf 'overlay\nbr_netfilter\n' > /etc/modules-load.d/k8s.conf
modprobe overlay
modprobe br_netfilter
cat > /etc/sysctl.d/k8s.conf <<EOF
net.ipv4.ip_forward = 1
net.bridge.bridge-nf-call-iptables = 1
net.bridge.bridge-nf-call-ip6tables = 1
EOF
sysctl --system > /dev/null
swapoff -a

apt-get update -q
apt-get install -yq apt-transport-https ca-certificates curl gpg containerd

mkdir -p /etc/containerd /etc/apt/keyrings
containerd config default | sed 's/SystemdCgroup = false/SystemdCgroup = true/' > /etc/containerd/config.toml
systemctl restart containerd
systemctl enable containerd

repo="https://pkgs.k8s.io/core:/stable:/v${K8S_MINOR}/deb/"
curl -fsSL "${repo}Release.key" | gpg --dearmor --yes -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
echo "deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] ${repo} /" > /etc/apt/sources.list.d/kubernetes.list
apt-get update -q
apt-get install -yq kubelet kubeadm kubectl cri-tools
echo "runtime-endpoint: unix:///run/containerd/containerd.sock" > /etc/crictl.yaml
apt-mark hold kubelet kubeadm kubectl
systemctl enable kubelet
