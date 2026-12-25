#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq sysstat

cat > /usr/local/bin/importer <<'EOF'
#!/usr/bin/env python3
import time
data = []
for i in range(20):
    data.append(bytearray(b'x' * 10 * 1024 * 1024)); time.sleep(0.05)
print('all the data is in memory', flush=True)
while True: time.sleep(5)
EOF
cat > /usr/local/bin/gateway <<'EOF'
#!/usr/bin/env python3
import resource, time
print('connections up to', resource.getrlimit(resource.RLIMIT_NOFILE)[0], flush=True)
files = []
try:
    for i in range(1000): files.append(open('/dev/null'))
except OSError as error: print('refused a connection:', error, flush=True)
while True: time.sleep(5)
EOF
cat > /usr/local/bin/report <<'EOF'
#!/usr/bin/env python3
while True: sum(range(100000))
EOF
chmod +x /usr/local/bin/importer /usr/local/bin/gateway /usr/local/bin/report
unit() { printf '[Unit]\nDescription=Service %s of the shop\n[Service]\nExecStart=/usr/local/bin/%s\n%s\n[Install]\nWantedBy=multi-user.target\n' "$1" "$1" "$2" > /etc/systemd/system/$1.service; }
unit importer $'MemoryMax=80M\nMemorySwapMax=0'
unit gateway 'LimitNOFILE=64'
unit report ''
sha256sum /usr/local/bin/importer /usr/local/bin/gateway /usr/local/bin/report > /var/lib/lab-programs
systemctl daemon-reload
systemctl enable --now importer gateway report
