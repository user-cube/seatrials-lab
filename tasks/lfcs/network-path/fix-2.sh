#!/bin/bash
set -euo pipefail
sed -i 's/^\( *\)tcp dport 22 accept$/\1tcp dport { 22, 8088 } accept/' /etc/nftables.conf
nft -c -f /etc/nftables.conf
systemctl restart nftables
sed -i 's/listen 127.0.0.1:8088;/listen 8088;/' /etc/nginx/sites-enabled/default
nginx -t
systemctl restart nginx
