#!/bin/bash
set -euo pipefail
echo 'vm.swappiness = 10' > /etc/sysctl.d/60-swap.conf
cat > /etc/sysctl.d/99-zz-vendor.conf <<'EOF'
# From the vendor of the old server
vm.swappiness = 80
kernel.panic = 10
EOF
sysctl -q --system
sysctl -q -w net.ipv4.ip_forward=0
# In a mock exam the machine can stop before the check. This keeps the value that it had.
cat > /etc/systemd/system/lab-watches.service <<'EOF'
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/true
ExecStop=/bin/sh -c 'cat /proc/sys/fs/inotify/max_user_watches > /var/lib/lab-watches'
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now lab-watches
