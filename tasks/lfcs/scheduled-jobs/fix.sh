#!/bin/bash
set -euo pipefail
(crontab -l -u backup | grep -v clean-old; echo '30 2 * * 1-5 /usr/local/bin/backup-shop') | crontab -u backup -
cat > /etc/systemd/system/report.service <<'EOF'
[Unit]
Description=Report of the shop

[Service]
Type=oneshot
ExecStart=/usr/local/bin/report-shop
EOF
cat > /etc/systemd/system/report.timer <<'EOF'
[Unit]
Description=Report of the shop, every 15 minutes

[Timer]
OnCalendar=*:00/15
Persistent=true

[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --now report.timer
