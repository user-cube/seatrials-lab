#!/bin/bash
set -euo pipefail
rm /srv/logs/.cache/old/core.1187
lsof +L1 /srv/logs || true
systemctl restart collector
cat > /etc/logrotate.d/shop <<'EOF'
/srv/logs/app.log {
    daily
    size 10M
    rotate 5
    compress
    missingok
    notifempty
}
EOF
logrotate -d /etc/logrotate.d/shop
