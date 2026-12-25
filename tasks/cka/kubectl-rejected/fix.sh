#!/bin/bash
set -euo pipefail
kubeadm certs renew apiserver
crictl stop "$(crictl ps -q --name kube-apiserver)"
