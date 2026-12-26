#!/bin/bash
set -euo pipefail
# The cables of this task are virtual. A service makes them each time that the machine starts.
cat > /usr/local/sbin/lab-network <<'EOF'
#!/bin/bash
ip netns add switch
ip -n switch link add sw type bridge
ip -n switch address add 10.40.0.1/24 dev sw
ip -n switch link set sw up
for n in 1 2; do
  ip link add port$n type veth peer name wire$n netns switch
  ip -n switch link set wire$n master sw
  ip -n switch link set wire$n up
done
ip link add port3 type veth peer name wire3
ip link set wire3 up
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
