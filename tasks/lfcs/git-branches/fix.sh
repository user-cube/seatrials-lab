#!/bin/bash
set -euo pipefail
cd /opt/site
git merge autumn || true
git status --short
cat > prices.txt <<'EOF'
tea 4 EUR
coffee 3 EUR
cake 5 EUR
EOF
git add prices.txt
git commit -m 'Merge the branch autumn'
git revert --no-edit "$(git log --format=%h --grep='^Change the title$' main)"
git tag -a v2.0 -m 'Autumn'
git push origin main v2.0
