#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq nftables iptables
systemctl disable --now nftables 2>/dev/null || true
# The cables of this task are virtual. A service makes them each time that the machine starts.
cat > /usr/local/sbin/lab-network <<'EOF'
#!/bin/bash
ip netns add dmz
ip link add dmz0 type veth peer name eth0 netns dmz
ip address add 192.168.50.1/24 dev dmz0
ip link set dmz0 up
ip -n dmz address add 192.168.50.10/24 dev eth0
ip -n dmz link set lo up
ip -n dmz link set eth0 up
ip -n dmz route add default via 192.168.50.1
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
for name in dmz shop admin; do mkdir -p /srv/$name; echo "$name" > /srv/$name/index.html; done
web() { printf '[Unit]\nAfter=lab-network.service\n[Service]\n%sExecStart=/usr/bin/python3 -m http.server %s --directory /srv/%s\n[Install]\nWantedBy=multi-user.target\n' "$3" "$2" "$1" > /etc/systemd/system/web-$1.service; }
web dmz 80 $'NetworkNamespacePath=/run/netns/dmz\n'
web shop 8000 ''
web admin 9000 ''
systemctl daemon-reload
systemctl enable --now web-dmz web-shop web-admin
