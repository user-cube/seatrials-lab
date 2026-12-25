#!/bin/bash
# An old address for the shop, and a program that sends packets without a word.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq tcpdump netcat-openbsd

echo '10.110.0.21 shop.lab' >> /etc/hosts
mkdir -p /usr/local/lib/reporter
cat > /usr/local/lib/reporter/reporter.py <<'EOF'
import socket, time
while True:
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        s.sendto(b'report', ('10.110.0.12', 7341))
    time.sleep(2)
EOF
cat > /etc/systemd/system/reporter.service <<'EOF'
[Service]
ExecStart=/usr/bin/python3 /usr/local/lib/reporter/reporter.py
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now reporter
