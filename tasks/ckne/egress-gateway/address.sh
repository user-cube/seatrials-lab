#!/bin/bash
# The second address of lab-w1, and the way to the partner.
set -euo pipefail
cat > /etc/systemd/system/partner-route.service <<'EOF'
[Unit]
After=network-online.target
Wants=network-online.target
# Cilium reads the addresses and the interfaces when it starts.
Before=containerd.service kubelet.service
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/bash -c 'dev=$(ip -4 -o addr show to 10.110.0.12 | cut -d" " -f2); ip addr replace 10.110.0.50/24 dev $dev; ip route replace 172.30.0.0/24 via 10.110.0.11 dev $dev'
[Install]
WantedBy=multi-user.target
EOF
systemctl enable --now partner-route
