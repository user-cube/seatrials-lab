#!/bin/bash
set -euo pipefail
sed -i 's/^net.ipv4.ip_forward = 0$/net.ipv4.ip_forward = 1/' /etc/sysctl.d/security-baseline.conf
sysctl --system > /dev/null
