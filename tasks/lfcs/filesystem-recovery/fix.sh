#!/bin/bash
set -euo pipefail
e2fsck -y -b 32768 -B 4096 /dev/loop20 || [ $? -le 2 ]
uuid=$(blkid -s UUID -o value /dev/loop20)
sed -i '\#/srv/data#d' /etc/fstab
echo "UUID=$uuid /srv/data ext4 defaults,nofail 0 2" >> /etc/fstab
systemctl daemon-reload
mount /srv/data
