#!/bin/bash
set -euo pipefail
mkdir -p /etc/nginx/tls
cd /etc/nginx/tls
umask 077
openssl req -new -newkey rsa:3072 -nodes -subj '/O=Shop/CN=shop.internal' -keyout shop-private -out shop.csr
cat > shop.ext <<'EOF'
subjectAltName = DNS:shop.internal, DNS:www.shop.internal
extendedKeyUsage = serverAuth
basicConstraints = CA:FALSE
EOF
openssl x509 -req -in shop.csr -CA /opt/ca/ca.crt -CAkey /opt/ca/ca-private -CAcreateserial -days 90 -extfile shop.ext -out shop.crt
chmod 644 shop.crt
cat > /etc/nginx/sites-available/shop <<'EOF'
server {
    listen 80 default_server;
    listen 443 ssl default_server;
    server_name shop.internal www.shop.internal;
    ssl_certificate     /etc/nginx/tls/shop.crt;
    ssl_certificate_key /etc/nginx/tls/shop-private;
    root /srv/shop;
}
EOF
nginx -t
systemctl reload nginx
install -m 644 /opt/ca/ca.crt /usr/local/share/ca-certificates/shop-ca.crt
update-ca-certificates
for file in /opt/certs/*.crt; do
  echo "$(date -d "$(openssl x509 -in "$file" -noout -enddate | cut -d= -f2)" +%s) $(basename "$file")"
done | sort -n | head -1 | cut -d' ' -f2 | tee /opt/ends-first.txt
sleep 1
curl https://shop.internal
openssl s_client -connect shop.internal:443 < /dev/null 2> /dev/null | openssl x509 -noout -issuer -dates -ext subjectAltName
