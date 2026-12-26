#!/bin/bash
set -euo pipefail
cat > /etc/systemd/system/stock.service <<'EOF'
[Unit]
Description=Stock of the shop
Wants=network-online.target
After=network-online.target

[Service]
User=stock
EnvironmentFile=/etc/stock.conf
ExecStart=/opt/stock/stock.py
Restart=on-failure
RestartSec=2
MemoryMax=100M
ProtectSystem=strict
ReadWritePaths=/var/lib/stock

[Install]
WantedBy=multi-user.target
EOF
systemd-analyze verify /etc/systemd/system/stock.service
systemctl daemon-reload
systemctl enable --now stock
sleep 1
systemctl kill --signal=KILL stock
sleep 4
curl http://localhost:8300
