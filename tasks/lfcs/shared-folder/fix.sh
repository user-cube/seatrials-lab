#!/bin/bash
set -euo pipefail
chmod -R o= /srv/design
setfacl -R -m g:design:rwX,u:eva:rX /srv/design
setfacl -R -d -m g:design:rwX,u:eva:rX,o::- /srv/design
getfacl /srv/design
su ana -c 'touch /srv/design/test'
su rui -c 'echo ok >> /srv/design/test' && rm /srv/design/test
