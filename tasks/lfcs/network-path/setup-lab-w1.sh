#!/bin/bash
# The shop listens only for its own machine, and the firewall does not know its port.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq nginx nftables tcpdump netcat-openbsd

echo 'the shop is open' > /var/www/html/index.html
cat > /etc/nginx/sites-enabled/default <<'EOF'
server {
    listen 127.0.0.1:8088;
    root /var/www/html;
}
EOF
systemctl enable nginx
systemctl restart nginx

cat > /etc/systemd/system/metrics.service <<'EOF'
[Service]
ExecStart=/usr/bin/python3 -m http.server 9100 --directory /var/empty
[Install]
WantedBy=multi-user.target
EOF
mkdir -p /var/empty
systemctl daemon-reload
systemctl enable --now metrics

cat > /etc/nftables.conf <<'EOF'
#!/usr/sbin/nft -f
flush ruleset

table inet filter {
    chain input {
        type filter hook input priority filter; policy drop;
        ct state established,related accept
        iif "lo" accept
        meta l4proto { icmp, ipv6-icmp } accept
        tcp dport 22 accept
        udp dport { 68, 546 } accept
    }
}
EOF
systemctl enable nftables
systemctl restart nftables
