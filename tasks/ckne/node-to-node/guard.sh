#!/bin/bash
# A firewall with one rule too many: it drops the tunnel between the nodes.
set -euo pipefail
cat > /etc/guard.nft <<'EOF'
#!/usr/sbin/nft -f
table inet guard
delete table inet guard
table inet guard {
  chain input {
    type filter hook input priority -10; policy accept;
    tcp dport 23 drop comment "no telnet"
    meta l4proto 4 drop comment "old tunnels"
  }
}
EOF
cat > /etc/systemd/system/guard.service <<'EOF'
[Unit]
Description=Firewall of the node
After=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/sbin/nft -f /etc/guard.nft
ExecReload=/usr/sbin/nft -f /etc/guard.nft

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now guard
