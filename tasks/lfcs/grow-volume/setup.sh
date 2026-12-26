#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq lvm2 xfsprogs
# The disks of this task are files. A service connects them each time that the machine starts.
mkdir -p /var/lib/lab-disks
truncate -s 400M /var/lib/lab-disks/loop20.img
truncate -s 1G /var/lib/lab-disks/loop21.img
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
pvcreate -q /dev/loop20
vgcreate -q data /dev/loop20
lvcreate -q -y -n app -l 100%FREE data
mkfs.ext4 -q /dev/data/app
mkdir -p /srv/app
echo '/dev/data/app /srv/app ext4 defaults 0 2' >> /etc/fstab
systemctl daemon-reload
mount /srv/app
head -c 280M /dev/urandom > /srv/app/orders.db
sha256sum /srv/app/orders.db > /var/lib/lab-app
cat > /usr/local/bin/lab-app <<'EOF'
#!/bin/bash
exec 3>> /srv/app/app.log
while true; do date >&3; sleep 2; done
EOF
chmod +x /usr/local/bin/lab-app
printf '[Service]\nExecStart=/usr/local/bin/lab-app\n[Install]\nWantedBy=multi-user.target\n' > /etc/systemd/system/shop-app.service
systemctl daemon-reload
systemctl enable --now shop-app
systemctl show shop-app -p MainPID --value > /var/lib/lab-pid
