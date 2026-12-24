#!/bin/bash
# Takes away what Calico left on the node: its configuration, routes and rules.
set -euo pipefail
mkdir -p /var/lib/old-cni
mv /etc/cni/net.d/* /var/lib/old-cni/
ip route flush proto 80
ip link set tunl0 down
iptables-save | grep -vi cali | iptables-restore
