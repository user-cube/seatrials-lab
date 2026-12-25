#!/bin/bash
set -euo pipefail
sed -i '/vm.swappiness/d' /etc/sysctl.d/99-zz-vendor.conf
echo 'net.ipv4.ip_forward = 1' > /etc/sysctl.d/70-router.conf
sysctl --system
sysctl -w fs.inotify.max_user_watches=300000
