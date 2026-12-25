#!/bin/bash
# The old application, on a machine and not in the cluster. It says the name of the machine.
set -euo pipefail
cat > /opt/billing.py <<'EOF'
import http.server


class App(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(f'billing on {__import__("socket").gethostname()}\n'.encode())


http.server.ThreadingHTTPServer(('', 9000), App).serve_forever()
EOF
cat > /etc/systemd/system/billing.service <<'EOF'
[Unit]
After=network-online.target
[Service]
ExecStart=/usr/bin/python3 /opt/billing.py
Restart=always
RestartSec=2
[Install]
WantedBy=multi-user.target
EOF
systemctl enable --now billing
