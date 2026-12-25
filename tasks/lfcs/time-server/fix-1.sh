#!/bin/bash
set -euo pipefail
cat > /etc/chrony/conf.d/server.conf <<'EOF'
allow 10.110.0.0/24
local stratum 10
EOF
systemctl restart chrony
