#!/bin/bash
set -euo pipefail
useradd --system --home-dir /var/lib/stock --create-home --shell /usr/sbin/nologin stock
mkdir -p /opt/stock
echo 'PORT=8300' > /etc/stock.conf
cat > /opt/stock/stock.py <<'EOF'
#!/usr/bin/env python3
import http.server, os
class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        with open('/var/lib/stock/requests', 'a') as f: f.write(self.path + '\n')
        self.send_response(200); self.end_headers(); self.wfile.write(b'stock ok\n')
    def log_message(self, *args): pass
http.server.HTTPServer(('', int(os.environ['PORT'])), Handler).serve_forever()
EOF
chmod +x /opt/stock/stock.py
