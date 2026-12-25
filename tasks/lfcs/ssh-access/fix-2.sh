#!/bin/bash
set -euo pipefail
rm /etc/ssh/sshd_config.d/10-old.conf
cat > /etc/ssh/sshd_config.d/00-access.conf <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
AllowGroups remote
EOF
usermod -aG remote ana
sshd -t
systemctl reload ssh
