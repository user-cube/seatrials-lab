#!/bin/bash
set -euo pipefail
cat >> /etc/exports <<'EOF'
/srv/docs 10.110.0.11(ro,sync,no_subtree_check)
/srv/upload 10.110.0.11(rw,sync,no_subtree_check)
EOF
exportfs -ra
exportfs -v
