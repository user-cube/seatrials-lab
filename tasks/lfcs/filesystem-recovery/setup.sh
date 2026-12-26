#!/bin/bash
set -euo pipefail
# The disks of this task are files. A service connects them each time that the machine starts.
mkdir -p /var/lib/lab-disks
truncate -s 300M /var/lib/lab-disks/loop20.img
cat > /usr/local/sbin/lab-disks <<'EOF'
#!/bin/bash
modprobe loop
for file in /var/lib/lab-disks/*.img; do
  disk=/dev/$(basename "$file" .img)
  [ -b "$disk" ] || mknod "$disk" b 7 "${disk#/dev/loop}"
  losetup "$disk" > /dev/null 2>&1 || losetup -P "$disk" "$file"
done
EOF
chmod +x /usr/local/sbin/lab-disks
cat > /etc/systemd/system/lab-disks.service <<'EOF'
[Unit]
Description=The disks of the lab
DefaultDependencies=no
After=systemd-remount-fs.service systemd-udevd.service
Before=local-fs-pre.target
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/local/sbin/lab-disks
[Install]
WantedBy=local-fs-pre.target
EOF
systemctl daemon-reload
systemctl enable --now lab-disks.service
udevadm settle
mkfs.ext4 -q -b 4096 -L data /dev/loop20
mkdir -p /srv/data
mount /dev/loop20 /srv/data
mkdir /srv/data/customers
for i in $(seq 1 40); do head -c 20000 /dev/urandom | base64 > /srv/data/customers/$i.txt; done
(cd /srv/data && sha256sum customers/*) > /var/lib/lab-files
blkid -s UUID -o value /dev/loop20 > /var/lib/lab-uuid
umount /srv/data
echo "UUID=$(cat /proc/sys/kernel/random/uuid) /srv/data ext4 defaults 0 2" >> /etc/fstab
systemctl daemon-reload
dd if=/dev/zero of=/dev/loop20 bs=4096 count=1 conv=notrunc,fsync status=none
