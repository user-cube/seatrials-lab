#!/bin/bash
# Two faults: a wrong path in the kubelet configuration, and a disabled service.
set -euo pipefail
sed -i 's#/etc/kubernetes/pki/ca.crt#/etc/kubernetes/pki/ca-cert.crt#' /var/lib/kubelet/config.yaml
grep -q ca-cert.crt /var/lib/kubelet/config.yaml
systemctl disable --now kubelet
