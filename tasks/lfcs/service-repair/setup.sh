#!/bin/bash
set -euo pipefail
useradd --system --home-dir /var/lib/orders --shell /usr/sbin/nologin orders
mkdir -p /opt/orders /opt/legacy
cat > /opt/orders/server.py <<'EOF'
import http.server, os
open('/var/lib/orders/started', 'w').close()
class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b'orders ok\n')
    def log_message(self, *args): pass
http.server.HTTPServer(('', 8080), Handler).serve_forever()
EOF
sha256sum /opt/orders/server.py > /var/lib/lab-orders
echo 'the old system is closed' > /opt/legacy/index.html
cat > /etc/systemd/system/orders.service <<'EOF'
[Unit]
Description=Orders of the shop
[Service]
User=orders
ExecStart=/usr/bin/python3.9 /opt/orders/server.py
[Install]
WantedBy=multi-user.target
EOF
cat > /etc/systemd/system/legacy-web.service <<'EOF'
[Unit]
Description=Web server of the old system
[Service]
ExecStart=/usr/bin/python3 -m http.server 8080 --directory /opt/legacy
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now legacy-web.service
systemctl start orders.service || true
