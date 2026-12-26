#!/bin/bash
set -euo pipefail
cat > /etc/ssh/ssh_config.d/files.conf <<'EOF'
Host files
  HostName lab-w1
  User ana
EOF
ssh-keyscan -t ed25519 lab-w1 > /etc/ssh/ssh_known_hosts
su - ana -c 'ssh-keygen -q -t ed25519 -N "" <<< ""'
su - ana -c 'sshpass -p harbour-2026 ssh-copy-id files'
su - ana -c 'ssh -o BatchMode=yes files hostname'
