#!/bin/bash
# The kubelet stopped the Pods of the backup before the restore. After a
# restart, it runs them again.
set -euo pipefail
systemctl restart kubelet
