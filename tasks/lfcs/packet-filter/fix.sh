#!/bin/bash
set -euo pipefail
echo 'net.ipv4.ip_forward = 1' > /etc/sysctl.d/70-router.conf
sysctl --system
cat > /etc/nftables.conf <<'EOF'
#!/usr/sbin/nft -f
flush ruleset

table ip nat {
  chain prerouting {
    type nat hook prerouting priority dstnat;
    tcp dport 8080 dnat to 192.168.50.10:80
  }
  chain postrouting {
    type nat hook postrouting priority srcnat;
    ip saddr 192.168.50.0/24 ip daddr != 192.168.50.0/24 masquerade
  }
}

table inet filter {
  chain input {
    type filter hook input priority filter; policy accept;
    iif "lo" accept
    tcp dport 9000 drop
  }
}
EOF
nft -c -f /etc/nftables.conf
systemctl enable nftables
systemctl restart nftables
