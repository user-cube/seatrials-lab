#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq acl

groupadd design
useradd -m -s /bin/bash -G design ana
useradd -m -s /bin/bash -G design rui
useradd -m -s /bin/bash eva
useradd -m -s /bin/bash guest
mkdir -p /srv/design/logos
echo 'blue' > /srv/design/colors.txt
echo 'a ship' > /srv/design/logos/ship.txt
printf '#!/bin/bash\necho done\n' > /srv/design/script.sh
chown -R ana:ana /srv/design
chmod -R u=rwX,g=rX,o=rX /srv/design
chmod 755 /srv/design/script.sh
