#!/bin/bash
# After the restart: SELinux is on, and it stops the web server.
set -euo pipefail
systemctl is-system-running --wait > /dev/null || true
[ "$(getenforce)" = Enforcing ]
[ "$(curl -s http://127.0.0.1:9000/)" = '12 boxes of tea' ]
[ "$(systemctl is-active nginx || true)" = failed ]
