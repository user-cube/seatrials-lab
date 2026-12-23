#!/bin/bash
set -euo pipefail
kubectl top pods -n media --containers --no-headers | sort -k4 -hr | awk 'NR==1 {print $1 "/" $2}' > /opt/top-container.txt
