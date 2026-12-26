#!/bin/bash
set -euo pipefail
vgextend data /dev/loop21
lvextend -r -L 750M data/app
lvcreate -y -n logs -L 320M data
mkfs.xfs /dev/data/logs
mkdir -p /srv/logs
echo '/dev/data/logs /srv/logs xfs defaults 0 0' >> /etc/fstab
systemctl daemon-reload
mount /srv/logs
