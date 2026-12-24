#!/bin/bash
set -euo pipefail
systemctl disable --now share.service
rm /etc/systemd/system/share.service
systemctl daemon-reload
DEBIAN_FRONTEND=noninteractive apt-get purge -yq vsftpd
rm /etc/sudoers.d/80-support
