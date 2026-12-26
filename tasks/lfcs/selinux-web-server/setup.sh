#!/bin/bash
# Turns SELinux on, which Ubuntu does not use, and prepares a web server that it blocks.
# The machine restarts 2 seconds after the end of this script.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq selinux-basics selinux-policy-default auditd nginx policycoreutils-python-utils setools

mkdir -p /srv/shop /srv/stock
echo 'welcome to the shop' > /srv/shop/index.html
echo '12 boxes of tea' > /srv/stock/index.html
cat > /etc/systemd/system/stock.service <<'EOF'
[Unit]
Description=Stock of the shop
[Service]
ExecStart=/usr/bin/python3 -m http.server 9000 --bind 127.0.0.1 --directory /srv/stock
[Install]
WantedBy=multi-user.target
EOF
rm /etc/nginx/sites-enabled/default
cat > /etc/nginx/conf.d/shop.conf <<'EOF'
server {
    listen 8099;
    root /srv/shop;
    location /stock/ {
        proxy_pass http://127.0.0.1:9000/;
    }
}
EOF
systemctl enable stock nginx

# The policy does not fit every service of Ubuntu: SSH stops. So it blocks only the web server, and logs the rest.
seinfo -a domain -x | awk 'NF == 1 && $1 ~ /_t$/ && $1 != "httpd_t" { print "(typepermissive " $1 ")" }' > /root/lab_web_only.cil
grep -q sshd_t /root/lab_web_only.cil
# "nginx -t", by hand, makes this file. Without the right type, the service can not use it.
echo '(typetransition unconfined_t var_run_t file "nginx.pid" httpd_runtime_t)' >> /root/lab_web_only.cil
semodule -i /root/lab_web_only.cil
rm /root/lab_web_only.cil

sed -i 's/^SELINUX=.*/SELINUX=enforcing/' /etc/selinux/config
selinux-activate
rm -f /.autorelabel
setfiles -F -e /proc -e /sys -e /dev -e /run /etc/selinux/default/contexts/files/file_contexts /
sync
systemd-run --on-active=2 systemctl reboot
