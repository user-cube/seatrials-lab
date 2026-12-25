#!/bin/bash
set -euo pipefail
echo '/shared /etc/auto.shared --timeout=60' > /etc/auto.master.d/shared.autofs
cat > /etc/auto.shared <<'EOF'
docs    -fstype=nfs4,ro lab-w1:/srv/docs
upload  -fstype=nfs4,rw lab-w1:/srv/upload
EOF
systemctl restart autofs
systemctl enable autofs
cat /shared/docs/prices.txt
su nobody -s /bin/bash -c 'touch /shared/upload/test && rm /shared/upload/test'
findmnt -t nfs4
