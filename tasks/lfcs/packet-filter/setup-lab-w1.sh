#!/bin/bash
set -euo pipefail
cat > /usr/local/bin/lab-who <<'EOF'
#!/usr/bin/env python3
import http.server
class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(self.client_address[0].encode() + b'\n')
    def log_message(self, *args): pass
http.server.ThreadingHTTPServer(('', 7000), Handler).serve_forever()
EOF
chmod +x /usr/local/bin/lab-who
printf '[Service]\nExecStart=/usr/local/bin/lab-who\n[Install]\nWantedBy=multi-user.target\n' > /etc/systemd/system/lab-who.service
systemctl daemon-reload
systemctl enable --now lab-who
