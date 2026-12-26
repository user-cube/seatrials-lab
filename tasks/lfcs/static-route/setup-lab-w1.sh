#!/bin/bash
set -euo pipefail
# The cables of this task are virtual. A service makes them each time that the machine starts.
cat > /usr/local/sbin/lab-network <<'EOF'
#!/bin/bash
ip netns add office
ip link add office0 type veth peer name eth0 netns office
ip address add 10.30.0.1/24 dev office0
ip link set office0 up
ip -n office address add 10.30.0.5/24 dev eth0
ip -n office link set lo up
ip -n office link set eth0 up
ip -n office route add default via 10.30.0.1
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
sysctl -q -w net.ipv4.ip_forward=0
