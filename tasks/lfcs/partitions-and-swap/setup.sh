#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq gdisk parted
# The disks of this task are files. A service connects them each time that the machine starts.
mkdir -p /var/lib/lab-disks
truncate -s 1G /var/lib/lab-disks/loop22.img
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
swapoff -a
