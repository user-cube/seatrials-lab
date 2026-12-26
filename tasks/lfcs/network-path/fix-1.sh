#!/bin/bash
set -euo pipefail
sed -i 's/^10.110.0.21 shop.lab$/10.110.0.12 shop.lab/' /etc/hosts
timeout 10 tcpdump -ni any -c 1 'udp and dst host 10.110.0.12' | tee /tmp/packet
grep -oE '10\.110\.0\.12\.[0-9]+' /tmp/packet | cut -d. -f5 > /opt/port.txt
rm /tmp/packet
