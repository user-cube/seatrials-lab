#!/bin/bash
# A small Git server on lab-cp. The nodes and the Pods use the same address: http://git.platform/<name>.git
set -euo pipefail
cat > /etc/gitconfig <<'EOF'
[user]
  name = Platform Team
  email = platform@example.com
[init]
  defaultBranch = main
[safe]
  directory = *
[http]
  receivepack = true
[advice]
  detachedHead = false
EOF
mkdir -p /srv/git
cat > /usr/local/bin/git-server <<'EOF'
#!/usr/bin/env python3
"""Serves /srv/git over HTTP, with the program that Git has for this."""
import os, subprocess
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

class Git(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def answer(self):
        path, _, query = self.path.partition("?")
        if self.headers.get("Transfer-Encoding") == "chunked":
            body = b""
            while size := int(self.rfile.readline().split(b";")[0], 16):
                body += self.rfile.read(size); self.rfile.readline()
            self.rfile.readline()
        else:
            body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        env = dict(os.environ, GIT_PROJECT_ROOT="/srv/git", GIT_HTTP_EXPORT_ALL="1", PATH_INFO=path, QUERY_STRING=query,
                   REQUEST_METHOD=self.command, CONTENT_TYPE=self.headers.get("Content-Type", ""), CONTENT_LENGTH=str(len(body)),
                   HTTP_CONTENT_ENCODING=self.headers.get("Content-Encoding", ""), GIT_PROTOCOL=self.headers.get("Git-Protocol", ""))
        head, _, data = subprocess.run(["git", "http-backend"], input=body, env=env, stdout=subprocess.PIPE).stdout.partition(b"\r\n\r\n")
        fields = dict(line.split(": ", 1) for line in head.decode().split("\r\n") if ": " in line)
        self.send_response(int(fields.pop("Status", "200").split()[0]))
        for name, value in fields.items():
            if name.lower() != "content-length": self.send_header(name, value)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)
    do_GET = do_POST = answer
    def log_message(self, *args): pass

ThreadingHTTPServer(("", 3000), Git).serve_forever()
EOF
chmod 755 /usr/local/bin/git-server
cat > /etc/systemd/system/git-server.service <<'EOF'
[Unit]
Description=Git over HTTP
[Service]
ExecStart=/usr/local/bin/git-server
Restart=always
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now git-server
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: platform
---
apiVersion: v1
kind: Service
metadata:
  name: git
  namespace: platform
spec:
  ports:
    - name: http
      port: 80
      targetPort: 3000
---
apiVersion: discovery.k8s.io/v1
kind: EndpointSlice
metadata:
  name: git
  namespace: platform
  labels:
    kubernetes.io/service-name: git
addressType: IPv4
ports:
  - name: http
    port: 3000
endpoints:
  - addresses: [10.110.0.11]
EOF
echo "$(kubectl get service git -n platform -o jsonpath='{.spec.clusterIP}') git.platform" >> /etc/hosts
