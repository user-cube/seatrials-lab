#!/bin/bash
set -euo pipefail
sed -i '/l4proto 4 /d' /etc/guard.nft
systemctl restart guard
