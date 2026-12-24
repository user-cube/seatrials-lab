#!/bin/bash
# The server of the partner: a network of its own on this node, which accepts only one address.
set -euo pipefail
cat > /usr/local/lib/partner.py <<'EOF'
import http.server
import socketserver


class Partner(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        client = self.client_address[0]
        known = client == '10.110.0.50'
        self.send_response(200 if known else 403)
        self.end_headers()
        self.wfile.write(f"{'welcome' if known else 'refused'}, {client}\n".encode())

    def log_message(self, *args):
        pass


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


Server(('172.30.0.1', 8080), Partner).serve_forever()
EOF
cat > /usr/local/sbin/partner-network <<'EOF'
#!/bin/bash
set -e
ip netns add partner
ip link add partner0 type veth peer name eth0 netns partner
ip addr add 172.30.0.254/24 dev partner0
ip link set partner0 up
ip -n partner addr add 172.30.0.1/24 dev eth0
ip -n partner link set lo up
ip -n partner link set eth0 up
ip -n partner route add default via 172.30.0.254
EOF
chmod +x /usr/local/sbin/partner-network
cat > /etc/systemd/system/partner.service <<'EOF'
[Unit]
After=network-online.target
Wants=network-online.target
# Cilium reads the addresses and the interfaces when it starts.
Before=containerd.service kubelet.service
[Service]
ExecStartPre=/usr/local/sbin/partner-network
ExecStart=ip netns exec partner python3 /usr/local/lib/partner.py
[Install]
WantedBy=multi-user.target
EOF
systemctl enable --now partner
for _ in $(seq 20); do if curl -s -m 1 http://172.30.0.1:8080; then exit 0; fi; sleep 1; done
echo "the server of the partner does not run" >&2; exit 1
