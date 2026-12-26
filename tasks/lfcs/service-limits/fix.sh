#!/bin/bash
set -euo pipefail
systemctl set-property importer MemoryMax=300M
systemctl set-property report CPUQuota=20%
mkdir -p /etc/systemd/system/gateway.service.d
cat > /etc/systemd/system/gateway.service.d/files.conf <<'EOF'
[Service]
LimitNOFILE=4096
EOF
systemctl daemon-reload
systemctl restart gateway importer
sleep 5
systemctl is-active importer gateway report
grep 'open files' "/proc/$(systemctl show gateway -p MainPID --value)/limits"
systemd-cgtop -n 2 -b --depth=2 | tail -20
