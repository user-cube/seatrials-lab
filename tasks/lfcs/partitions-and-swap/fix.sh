#!/bin/bash
set -euo pipefail
parted -s /dev/loop22 mklabel gpt mkpart shared ext4 1MiB 601MiB mkpart swap linux-swap 601MiB 100%
partprobe /dev/loop22
udevadm settle
lsblk /dev/loop22
mkfs.ext4 -q -L shared /dev/loop22p1
mkswap /dev/loop22p2
fallocate -l 256M /swapfile
chmod 600 /swapfile
mkswap /swapfile
mkdir -p /srv/shared
cat >> /etc/fstab <<EOF
UUID=$(blkid -s UUID -o value /dev/loop22p1) /srv/shared ext4 noexec,noatime 0 2
UUID=$(blkid -s UUID -o value /dev/loop22p2) none swap sw,pri=10 0 0
/swapfile none swap sw,pri=5 0 0
EOF
systemctl daemon-reload
mount -a
swapon -a
