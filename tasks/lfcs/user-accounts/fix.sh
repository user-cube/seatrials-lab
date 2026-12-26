#!/bin/bash
set -euo pipefail
groupadd -g 3000 web
useradd -u 3001 -m -s /bin/bash -G web ana
useradd -u 3002 -M -s /usr/sbin/nologin -G web -e 2027-12-31 rui
chage -M 90 -W 14 ana
chage -l ana
usermod --lock --expiredate 1 --shell /usr/sbin/nologin tom
rm /etc/sudoers.d/tom
cat > /etc/sudoers.d/web <<'EOF'
%web ALL=(root) NOPASSWD: /usr/bin/systemctl restart nginx
EOF
chmod 440 /etc/sudoers.d/web
visudo -c
