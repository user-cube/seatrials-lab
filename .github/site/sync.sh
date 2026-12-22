#!/usr/bin/env bash
# Writes the tasks of this checkout to the website checked out in $1, in content/<exam>/lab.json for each exam, and says
# if any of these files changed or was missing. The site job in .github/workflows/test.yml runs it after each release,
# and then pull-request.sh.
# Usage: bash .github/site/sync.sh <website folder>
set -euo pipefail
site=$1

for exam in tasks/*/exam.yaml; do
  exam=$(basename "$(dirname "$exam")")
  mkdir -p "$site/content/$exam"
  go run ./cmd/seatrials export "$exam" > "$site/content/$exam/lab.json"
done

cd "$site"
if [ -z "$(git status --porcelain -- 'content/*/lab.json')" ]; then changed=false; else changed=true; fi
echo "changed=$changed"
if [ -n "${GITHUB_OUTPUT:-}" ]; then echo "changed=$changed" >> "$GITHUB_OUTPUT"; fi
