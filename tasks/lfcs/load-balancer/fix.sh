#!/bin/bash
set -euo pipefail
cat > /etc/nginx/sites-available/shop <<'EOF'
upstream shop {
    server lab-w1:8081;
    server lab-w1:8082;
    server lab-w1:8083 backup;
}

server {
    listen 80 default_server;

    location / {
        proxy_pass http://shop;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location = /status {
        return 200 "ok\n";
    }
}
EOF
ln -s /etc/nginx/sites-available/shop /etc/nginx/sites-enabled/shop
rm /etc/nginx/sites-enabled/default
nginx -t
systemctl reload nginx
systemctl enable nginx
sleep 2
for _ in $(seq 6); do curl -s http://localhost/; done
curl http://localhost/status
