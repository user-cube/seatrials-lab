# Join the work of a team with Git

`merge` joins two histories. `revert` makes a new commit with the opposite of an old one, so nobody loses anything.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. See the two branches

```bash
cd /opt/site
git log --oneline --graph --all
```

## 2. Join the branch

```bash
cd /opt/site
git merge autumn || true
git status --short
```

There is a conflict: both branches changed the same lines of `prices.txt`. `UU` in the list means this. Git writes the two versions in the file. Leave only the right lines:

```bash
cat > prices.txt <<'EOF'
tea 4 EUR
coffee 3 EUR
cake 5 EUR
EOF
git add prices.txt
git commit -m 'Merge the branch autumn'
```

`git add` says that the conflict is solved.

## 3. Undo the mistake

```bash
git revert --no-edit "$(git log --format=%h --grep='^Change the title$' main)"
```

## 4. Add the tag, and send everything

```bash
git tag -a v2.0 -m 'Autumn'
git push origin main v2.0
```

`git push` alone does not send the tags.

## 5. Confirm

```bash
git log --oneline --graph
git ls-remote origin
```

## Good to know

- `git merge --abort` goes back to the state before the merge.
- `git reset --hard <commit>` takes commits out of the history. Do not use it on a branch that others already have.
- `git log -S<text>` finds the commits that added or removed a text, and `git blame <file>` says who wrote each line.
- `git stash` keeps your changes for later, when you need a clean folder now.

## Read more

- `man gittutorial`, `man git-merge`, `man git-revert`
- [Git: Basic Branching and Merging](https://git-scm.com/book/en/v2/Git-Branching-Basic-Branching-and-Merging)
