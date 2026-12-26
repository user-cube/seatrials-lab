#!/bin/bash
set -euo pipefail
sed -i 's#/usr/bin/python3.9#/usr/bin/python3#' /etc/systemd/system/orders.service
systemctl daemon-reload
install -d -o orders -g orders /var/lib/orders
systemctl disable --now legacy-web
systemctl enable orders
systemctl restart orders
