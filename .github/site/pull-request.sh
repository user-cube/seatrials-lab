#!/usr/bin/env bash
# Commits each content/<exam>/lab.json that sync.sh changed in the website checked out in $1 to the branch lab-tasks,
# and opens a pull request or updates the one still open. The commit is made with the API and names no author: then
# GitHub signs it for the app that owns the token, and it shows as verified. A commit made with git here would not be.
# Usage: GH_TOKEN=<token of the app> bash .github/site/pull-request.sh <website folder> <version>
set -euo pipefail
site=$1 version=$2 branch=lab-tasks
export GH_REPO=user-cube/seatrials
api=repos/$GH_REPO/git

# The files that changed, and those of a new exam, which git does not know yet.
files=$(git -C "$site" ls-files --modified --others -- 'content/*/lab.json')
exams=$(cut -d/ -f2 <<< "$files")
if [ "$(wc -l <<< "$exams")" -eq 1 ]; then scope="($exams)"; else scope=; fi
title="feat$scope: update the tasks to seatrials-lab $version"
release=https://github.com/user-cube/seatrials-lab/releases/tag/$version

parent=$(git -C "$site" rev-parse HEAD)
base=$(git -C "$site" rev-parse 'HEAD^{tree}')
tree=$(while read -r file; do
  jq -n --arg path "$file" --rawfile content "$site/$file" '{path: $path, mode: "100644", type: "blob", content: $content}'
done <<< "$files" | jq -s --arg base "$base" '{base_tree: $base, tree: .}' |
  gh api "$api/trees" --input - --jq .sha)
commit=$(jq -n --arg message "$title"$'\n\n'"Exported by the release of seatrials-lab $version: $release" --arg tree "$tree" --arg parent "$parent" \
  '{message: $message, tree: $tree, parents: [$parent]}' |
  gh api "$api/commits" --input - --jq .sha)

# The branch belongs to this job. It moves once, to the finished commit: an open pull request with no commits would close.
if gh api "$api/ref/heads/$branch" --silent 2>/dev/null; then
  gh api -X PATCH "$api/refs/heads/$branch" -f sha="$commit" -F force=true --silent
else
  gh api "$api/refs" -f ref="refs/heads/$branch" -f sha="$commit" --silent
fi

body="The tasks of [seatrials-lab $version]($release), exported with \`seatrials export\` for: $(paste -sd, - <<< "$exams" | sed 's/,/, /g')."
if [ -n "$(gh pr list --head "$branch" --state open --json number --jq '.[].number')" ]; then
  gh pr edit "$branch" --title "$title" --body "$body"
else
  gh pr create --base main --head "$branch" --title "$title" --body "$body"
fi
