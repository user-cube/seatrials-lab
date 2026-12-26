#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq cron

for name in backup report; do
  printf '#!/bin/bash\ndate >> /var/log/%s-shop.log\n' $name > /usr/local/bin/$name-shop
  chmod +x /usr/local/bin/$name-shop
done
touch /var/log/backup-shop.log; chown backup /var/log/backup-shop.log
usermod --shell /bin/bash backup
printf 'MAILTO=""\n* * * * * /usr/local/bin/clean-old\n0 6 1 * * /usr/bin/true monthly\n' | crontab -u backup -
systemctl enable --now cron
