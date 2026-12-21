#!/bin/bash
set -euo pipefail
sed -i 's#/etc/kubernetes/pki/ca-cert.crt#/etc/kubernetes/pki/ca.crt#' /var/lib/kubelet/config.yaml
systemctl enable --now kubelet
