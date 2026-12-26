#!/bin/bash
set -euo pipefail
pid=$(pidstat -d 5 1 | awk '/Average/ && $4 ~ /^[0-9.]+$/ { print $5, $3 }' | sort -n | tail -1 | cut -d' ' -f2)
name=$(ps -o unit= -p "$pid" | xargs basename -s .service)
echo "$name" | tee /opt/busiest.txt
systemctl set-property "$name" IOWriteBandwidthMax="/var/tmp 2M"
