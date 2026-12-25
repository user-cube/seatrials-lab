#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq openssh-server

groupadd remote
user=$(getent passwd | awk -F: '$3 >= 500 && $3 < 60000 && $6 ~ /^\/home/ { print $1 }' | head -1)
usermod -aG remote "$user"
useradd -m -s /bin/bash ana; echo 'ana:harbour-2026' | chpasswd
useradd -m -s /bin/bash tom
cat > /etc/ssh/sshd_config.d/10-old.conf <<'EOF'
# From the old server
PasswordAuthentication yes
PermitRootLogin yes
EOF
systemctl reload ssh || systemctl restart ssh
