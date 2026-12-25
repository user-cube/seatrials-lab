#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq git

export HOME=/root
git config --system init.defaultBranch main
git config --system user.name 'Shop Team'
git config --system user.email shop@example.com
mkdir -p /srv/git
git init -q --bare /srv/git/site.git
git clone -q /srv/git/site.git /opt/site 2>/dev/null
cd /opt/site
commit() { git add -A; git commit -q -m "$1"; }
printf 'The tea shop\n' > title.txt; printf 'tea 3 USD\ncoffee 2 USD\ncake 4 USD\n' > prices.txt; commit 'First version'
git switch -q -c autumn
printf 'tea 4 USD\ncoffee 3 USD\ncake 5 USD\n' > prices.txt; commit 'Change the prices for autumn'
printf 'pumpkin soup\n' > menu.txt; commit 'Add the soup'
git switch -q main
printf 'The best shop in the universe\n' > title.txt; commit 'Change the title'
printf 'tea 3 EUR\ncoffee 2 EUR\ncake 4 EUR\n' > prices.txt; commit 'Use the euro'
printf 'Open from 9 to 18\n' > hours.txt; commit 'Add the hours'
git push -q origin main autumn
git branch -q --set-upstream-to=origin/main main
git rev-parse main autumn > /var/lib/lab-commits
