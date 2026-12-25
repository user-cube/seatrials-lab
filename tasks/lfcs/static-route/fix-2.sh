#!/bin/bash
set -euo pipefail
card=$(ip -o -4 address show to 10.110.0.11 | awk '{ print $2 }')
cat > /etc/netplan/95-shop.yaml <<EOF
network:
  version: 2
  ethernets:
    lan0:
      addresses:
        - 10.20.0.10/24
        - fd00:20::10/64
    $card:
      routes:
        - to: 10.30.0.0/24
          via: 10.110.0.12
EOF
chmod 600 /etc/netplan/95-shop.yaml
netplan apply
echo '10.30.0.5 files.shop.internal' >> /etc/hosts
timeout 20 bash -c 'until ping -c 1 -W 1 files.shop.internal; do sleep 1; done'
ip route get 10.30.0.5
