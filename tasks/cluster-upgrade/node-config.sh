#!/bin/bash
# Upgrades the kubelet configuration of the worker.
set -euo pipefail
kubeadm upgrade node
