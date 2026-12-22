#!/usr/bin/env bash
# Writes the tasks of this checkout to the website checked out in $1, and says if content/cka/lab.json changed or was
# missing. The site job in .github/workflows/test.yml runs it after each release, and then pull-request.sh.
# Usage: bash .github/site/sync.sh <website folder>
set -euo pipefail
site=$1 file=content/cka/lab.json

mkdir -p "$site/${file%/*}"
go run ./cmd/seatrials export > "$site/$file"

cd "$site"
if [ -z "$(git status --porcelain -- "$file")" ]; then changed=false; else changed=true; fi
echo "changed=$changed"
if [ -n "${GITHUB_OUTPUT:-}" ]; then echo "changed=$changed" >> "$GITHUB_OUTPUT"; fi
