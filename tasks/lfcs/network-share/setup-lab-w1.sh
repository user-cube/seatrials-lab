#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq nfs-kernel-server

mkdir -p /srv/docs /srv/upload
echo 'price list' > /srv/docs/prices.txt
chmod 1777 /srv/upload
systemctl enable --now nfs-server
