#!/bin/bash
# Upgrades the control plane, and then drains its node.
set -euo pipefail
kubeadm upgrade apply -y "$(kubeadm version -o short)"
kubectl drain lab-cp --ignore-daemonsets --delete-emptydir-data --timeout=120s
