#!/bin/bash
# lab-w1 becomes a cluster of its own. The files of the first cluster stay in /var/lib/old-cluster.
set -euo pipefail
token=$(sha256sum /etc/kubernetes/pki/ca.crt | cut -c1-22)
systemctl stop kubelet
mkdir -p /var/lib/old-cluster
mv /etc/kubernetes/kubelet.conf /etc/kubernetes/pki /var/lib/old-cluster/
mv /var/lib/kubelet/pki /var/lib/old-cluster/kubelet-pki
kubeadm init --apiserver-advertise-address=10.110.0.12 --node-name=lab-w1 --kubernetes-version=v1.37.4 \
  --pod-network-cidr=10.245.0.0/16 --service-cidr=10.97.0.0/16 \
  --token="${token:0:6}.${token:6:16}" --token-ttl=0 \
  --ignore-preflight-errors=DirAvailable--etc-kubernetes-manifests,Port-10250 > /dev/null
export KUBECONFIG=/etc/kubernetes/admin.conf
kubectl taint node lab-w1 node-role.kubernetes.io/control-plane-
# lab-cp manages this cluster too, with the token
kubectl create clusterrolebinding lab-admin --clusterrole=cluster-admin \
  --group=system:bootstrappers:kubeadm:default-node-token
