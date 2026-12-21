#!/usr/bin/env bash
# Writes the tasks of this checkout to the website checked out in $1, and commits them on the branch lab-tasks when
# content/cka/lab.json changed or is missing. The site job in .github/workflows/test.yml runs it after each release.
# Usage: bash .github/site/sync.sh <website folder> <version>
set -euo pipefail
site=$1 version=$2 file=content/cka/lab.json

mkdir -p "$site/${file%/*}"
go run ./cmd/seatrials export > "$site/$file"

cd "$site"
if git ls-files --error-unmatch "$file" >/dev/null 2>&1 && git diff --quiet -- "$file"; then
  changed=false
else
  git switch -q -C lab-tasks
  git add "$file"
  git commit -q -m "feat(cka): update the tasks to seatrials-lab $version" \
    -m "Exported by the release of seatrials-lab $version: https://github.com/user-cube/seatrials-lab/releases/tag/$version"
  changed=true
fi
echo "changed=$changed"
if [ -n "${GITHUB_OUTPUT:-}" ]; then echo "changed=$changed" >> "$GITHUB_OUTPUT"; fi
