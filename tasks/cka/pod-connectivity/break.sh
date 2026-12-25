#!/bin/bash
# The node no longer forwards packets. The name of the file puts it after k8s.conf, so it wins.
set -euo pipefail
cat > /etc/sysctl.d/security-baseline.conf <<'EOF'
# Security baseline
net.ipv4.conf.all.accept_redirects = 0
net.ipv4.conf.all.send_redirects = 0
net.ipv4.ip_forward = 0
kernel.dmesg_restrict = 1
EOF
sysctl -q -p /etc/sysctl.d/security-baseline.conf
[ "$(sysctl -n net.ipv4.ip_forward)" = 0 ]
