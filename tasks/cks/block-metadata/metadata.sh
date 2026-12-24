#!/bin/bash
# A small web server at the address of the metadata service of the clouds.
set -euo pipefail
mkdir -p /srv/metadata/latest/meta-data
echo node-admin > /srv/metadata/latest/meta-data/role
cat > /etc/systemd/system/metadata.service <<'EOF'
[Unit]
After=network.target
[Service]
ExecStartPre=/usr/sbin/ip address replace 169.254.169.254/32 dev lo
ExecStart=/usr/bin/python3 -m http.server 80 --bind 169.254.169.254 --directory /srv/metadata
Restart=always
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now metadata.service
for _ in $(seq 20); do
  if curl -fs -m 2 http://169.254.169.254/latest/meta-data/role > /dev/null; then exit 0; fi
  sleep 1
done
echo "the metadata service does not answer" >&2
exit 1
