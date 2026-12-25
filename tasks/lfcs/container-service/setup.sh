#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq podman

mkdir -p /opt/shop /srv/prices
echo 'welcome to the shop' > /opt/shop/index.html
echo 'tea 3' > /srv/prices/today.txt
cat > /opt/shop/Containerfile <<'EOF'
FROM docker.io/library/nginx:alpine
COPY index.html /usr/share/nginx/html/index.html
EOF
podman pull -q docker.io/library/nginx:alpine
