#!/bin/bash
set -euo pipefail
sed -i -E 's/^(pool|server) /# &/' /etc/chrony/chrony.conf
echo 'server lab-w1 iburst' > /etc/chrony/sources.d/lab.sources
systemctl restart chrony
timedatectl set-timezone Europe/Lisbon
for _ in $(seq 15); do grep -q '\^\* lab-w1' <<< "$(chronyc sources)" && break; sleep 2; done
chronyc sources
timedatectl
