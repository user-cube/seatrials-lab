#!/bin/bash
# Points the node to the packages of the new version, and upgrades kubeadm.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
sed -i 's#/v1.37/#/v1.38/#' /etc/apt/sources.list.d/kubernetes.list
apt-get update -q
apt-mark unhold kubeadm
apt-get install -yq kubeadm
apt-mark hold kubeadm
