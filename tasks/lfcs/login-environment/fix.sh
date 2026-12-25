#!/bin/bash
set -euo pipefail
cat > /etc/profile.d/shop.sh <<'EOF'
export SHOP_REGION=eu-west
export PATH="$PATH:/opt/shop/bin"
EOF
echo "alias ll='ls -la'" >> /home/ana/.bash_aliases
chown ana: /home/ana/.bash_aliases
echo 'Be kind' > /etc/skel/RULES.txt
cat > /etc/security/limits.d/students.conf <<'EOF'
@students  -     nproc   100
@students  soft  nofile  2048
@students  hard  nofile  4096
EOF
su - ana -c shop-info
su - rui -c 'ulimit -Su; ulimit -Hu; ulimit -Sn; ulimit -Hn'
