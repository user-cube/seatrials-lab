#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq nginx openssl ca-certificates curl

mkdir -p /opt/ca /opt/certs /srv/shop
echo 'welcome to the shop' > /srv/shop/index.html
echo '10.110.0.11 shop.internal www.shop.internal' >> /etc/hosts
cd /opt/ca
openssl req -x509 -newkey rsa:3072 -nodes -days 3650 -subj '/O=Shop/CN=Shop CA' -keyout ca-private -out ca.crt 2>/dev/null
chmod 600 ca-private
names=(mail files stock billing vpn)
first=$((RANDOM % 5))
for i in 0 1 2 3 4; do
  days=$((200 + i * 30)); if [ $i = $first ]; then days=12; fi
  openssl req -x509 -newkey rsa:2048 -nodes -days $days -subj "/CN=${names[$i]}.internal" -keyout /dev/null -out /opt/certs/${names[$i]}.crt 2>/dev/null
done
echo "${names[$first]}.crt" > /var/lib/lab-first
printf 'server {\n    listen 80 default_server;\n    server_name shop.internal www.shop.internal;\n    root /srv/shop;\n}\n' > /etc/nginx/sites-available/shop
rm -f /etc/nginx/sites-enabled/default
ln -s /etc/nginx/sites-available/shop /etc/nginx/sites-enabled/shop
systemctl enable nginx
systemctl restart nginx
