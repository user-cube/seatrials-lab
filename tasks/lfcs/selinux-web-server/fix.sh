#!/bin/bash
set -euo pipefail
semanage port -a -t http_port_t -p tcp 8099
semanage fcontext -a -t httpd_sys_content_t '/srv/shop(/.*)?'
restorecon -Rv /srv/shop
setsebool -P httpd_can_network_connect on
systemctl restart nginx
