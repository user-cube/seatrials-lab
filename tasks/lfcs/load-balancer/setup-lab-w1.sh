#!/bin/bash
set -euo pipefail
cat > /usr/local/bin/shop-server <<'EOF'
#!/usr/bin/env python3
import http.server, sys
port = int(sys.argv[1])
class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.end_headers()
        self.wfile.write(f"{port} {self.headers.get('X-Real-IP', 'unknown')}\n".encode())
    def log_message(self, *args): pass
http.server.ThreadingHTTPServer(('', port), Handler).serve_forever()
EOF
chmod +x /usr/local/bin/shop-server
printf '[Service]\nExecStart=/usr/local/bin/shop-server %%i\n[Install]\nWantedBy=multi-user.target\n' > /etc/systemd/system/shop@.service
systemctl daemon-reload
systemctl enable --now shop@8081 shop@8082 shop@8083
