#!/bin/bash
# An FTP server from a package, a web server that somebody wrote as a service, and a user with all the rights.
set -euo pipefail
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -yq vsftpd
mkdir -p /srv/share
echo 'old files' > /srv/share/README
cat > /etc/systemd/system/share.service <<'EOF'
[Unit]
Description=Shared files
After=network.target
[Service]
ExecStart=/usr/bin/python3 -m http.server 8088 --directory /srv/share
Restart=always
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now share.service vsftpd.service
useradd --create-home --shell /bin/bash guest
echo 'guest ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/80-support
chmod 440 /etc/sudoers.d/80-support
for _ in $(seq 20); do
  if [ -n "$(ss -Hltn 'sport = :21')" ] && [ -n "$(ss -Hltn 'sport = :8088')" ]; then exit 0; fi
  sleep 1
done
echo "the two programs do not listen" >&2
exit 1
