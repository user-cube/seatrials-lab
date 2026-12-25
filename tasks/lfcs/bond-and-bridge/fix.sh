#!/bin/bash
set -euo pipefail
cat > /etc/netplan/95-ports.yaml <<'EOF'
network:
  version: 2
  ethernets:
    port1: {}
    port2: {}
    port3: {}
  bonds:
    bond0:
      interfaces: [port1, port2]
      addresses: [10.40.0.10/24]
      parameters:
        mode: active-backup
        mii-monitor-interval: 100
  bridges:
    br0:
      interfaces: [port3]
      addresses: [10.50.0.1/24]
EOF
chmod 600 /etc/netplan/95-ports.yaml
netplan apply
timeout 30 bash -c 'until ping -c 1 -W 1 10.40.0.1; do sleep 1; done'
cat /proc/net/bonding/bond0
ip -brief link show master br0
