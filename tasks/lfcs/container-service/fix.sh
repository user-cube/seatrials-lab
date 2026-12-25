#!/bin/bash
set -euo pipefail
podman build -t localhost/shop:1.0 /opt/shop
mkdir -p /etc/containers/systemd
cat > /etc/containers/systemd/shop.container <<'EOF'
[Unit]
Description=The shop

[Container]
ContainerName=shop
Image=localhost/shop:1.0
PublishPort=8080:80
Volume=/srv/prices:/usr/share/nginx/html/prices:ro
PodmanArgs=--memory=128m

[Service]
Restart=always

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl start shop
timeout 20 bash -c 'until curl -s http://localhost:8080; do sleep 1; done'
