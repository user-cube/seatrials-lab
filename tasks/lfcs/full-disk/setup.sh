#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq logrotate lsof
# The disks of this task are files. A service connects them each time that the machine starts.
mkdir -p /var/lib/lab-disks
truncate -s 300M /var/lib/lab-disks/loop23.img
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
mkfs.ext4 -q -m 0 -L logs /dev/loop23
mkdir -p /srv/logs
echo 'LABEL=logs /srv/logs ext4 defaults,nofail 0 2' >> /etc/fstab
systemctl daemon-reload
mount /srv/logs
for i in $(seq 1 60000); do echo "request $i of the shop"; done > /srv/logs/app.log
sha256sum < /srv/logs/app.log > /var/lib/lab-log
cat > /usr/local/bin/collector <<'EOF'
#!/usr/bin/env python3
import os, time
name = '/srv/logs/debug.tmp'
file = open(name, 'wb')
file.write(b'0' * 120 * 1024 * 1024); file.flush(); os.unlink(name)
while True: time.sleep(5)
EOF
chmod +x /usr/local/bin/collector
printf '[Service]\nExecStart=/usr/local/bin/collector\n[Install]\nWantedBy=multi-user.target\n' > /etc/systemd/system/collector.service
systemctl daemon-reload
systemctl enable --now collector
for _ in $(seq 20); do grep -q debug.tmp <<< "$(lsof +L1 /srv/logs 2>/dev/null)" && break; sleep 1; done
sleep 1
systemctl show collector -p MainPID --value > /var/lib/lab-collector
mkdir -p /srv/logs/.cache/old
cat /dev/zero > /srv/logs/.cache/old/core.1187 2>/dev/null || true
# After a restart of the service, it does not write the big file again.
cat > /usr/local/bin/collector.new <<'EOF'
#!/usr/bin/env python3
import time
while True: time.sleep(5)
EOF
chmod +x /usr/local/bin/collector.new
mv /usr/local/bin/collector.new /usr/local/bin/collector
