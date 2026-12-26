#!/bin/bash
set -euo pipefail
# The cables of this task are virtual. A service makes them each time that the machine starts.
cat > /usr/local/sbin/lab-network <<'EOF'
#!/bin/bash
ip link add lan0 type veth peer name lan0-wire
ip link set lan0-wire up
EOF
chmod +x /usr/local/sbin/lab-network
cat > /etc/systemd/system/lab-network.service <<'EOF'
[Unit]
Description=The network of the lab
Before=systemd-networkd.service
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/local/sbin/lab-network
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now lab-network
