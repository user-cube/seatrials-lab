#!/bin/bash
set -euo pipefail
install -d -m 0755 /etc/apt/keyrings
curl -fsS http://lab-w1:8000/shop.asc -o /etc/apt/keyrings/shop.asc
echo 'deb [signed-by=/etc/apt/keyrings/shop.asc] http://lab-w1:8000/ ./' > /etc/apt/sources.list.d/shop.list
apt-get update
apt-cache madison shop-agent
apt-get install -y shop-agent=1.1
apt-mark hold shop-agent
apt-get install -y --reinstall tree
dpkg -S "$(readlink -f /usr/bin/whatis)" | cut -d: -f1 | tee /opt/owner.txt
