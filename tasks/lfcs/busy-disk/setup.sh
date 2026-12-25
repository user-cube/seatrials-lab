#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq sysstat iotop

names=(cache index sync)
busy=${names[RANDOM % 3]}
echo "$busy" > /var/lib/lab-busy
cat > /usr/local/bin/lab-writer <<'EOF'
#!/usr/bin/env python3
import os, sys, time, mmap
name, rate = sys.argv[1], int(open('/var/lib/lab-rate-' + sys.argv[1]).read())
size = 128 * 1024
block = mmap.mmap(-1, size); block.write(b'x' * size)
file = os.open('/var/tmp/' + name + '.data', os.O_WRONLY | os.O_CREAT | os.O_DIRECT)
while True:
    begin = time.time()
    os.lseek(file, 0, 0)
    for _ in range(rate): os.write(file, block)
    time.sleep(max(0, 1 - (time.time() - begin)))
EOF
chmod +x /usr/local/bin/lab-writer
for name in "${names[@]}"; do
  if [ "$name" = "$busy" ]; then echo 80; else echo 1; fi > /var/lib/lab-rate-$name
  printf '[Unit]\nDescription=Service %s of the shop\n[Service]\nExecStart=/usr/local/bin/lab-writer %s\n[Install]\nWantedBy=multi-user.target\n' $name $name > /etc/systemd/system/$name.service
done
systemctl daemon-reload
systemctl enable --now cache index sync
