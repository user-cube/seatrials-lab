#!/bin/bash
# Istio with an egress gateway, and a partner outside the cluster.
set -euo pipefail
version=1.31.6
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=839e7d6eb069825c1c434f3c0e84f39e4173d61ab4830d18fa130f641be4e4b0 ;;
  arm64) sum=0c8e4ca6d93f9ebeab2aff21abffd32e0195b3b0c39fee34f89b9c329a8fffb6 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
cat > /tmp/istio.yaml <<'EOF'
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: minimal
  meshConfig:
    accessLogFile: /dev/stdout
  components:
    egressGateways:
      - name: istio-egressgateway
        enabled: true
EOF
istioctl install -y -f /tmp/istio.yaml \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
rm /tmp/istio.yaml
# The partner is a program on this node, outside the cluster, with a name in the DNS of the cluster.
cat > /opt/partner.py <<'EOF'
import http.server


class App(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'partner\n')


http.server.ThreadingHTTPServer(('10.110.0.11', 80), App).serve_forever()
EOF
cat > /etc/systemd/system/partner.service <<'EOF'
[Unit]
After=network-online.target
[Service]
ExecStart=/usr/bin/python3 /opt/partner.py
Restart=always
RestartSec=2
[Install]
WantedBy=multi-user.target
EOF
systemctl enable --now partner
kubectl get configmap coredns -n kube-system -o json |
  jq '.data.Corefile |= sub("(?<a>\n *)forward "; "\(.a)hosts {\(.a)  10.110.0.11 partner.example.com\(.a)  fallthrough\(.a)}\(.a)forward ")' | kubectl apply -f -
kubectl rollout restart deployment coredns -n kube-system
kubectl rollout status deployment coredns -n kube-system --timeout=120s
kubectl create namespace shop
kubectl label namespace shop istio-injection=enabled
kubectl create deployment web -n shop --image=nginx:alpine
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: partner
  namespace: shop
spec:
  hosts: [partner.example.com]
  location: MESH_EXTERNAL
  resolution: STATIC
  endpoints:
    - address: 10.110.0.11
  ports:
    - number: 80
      name: http
      protocol: HTTP
EOF
for d in $(kubectl get deployments -n shop -o name); do kubectl rollout status "$d" -n shop --timeout=180s; done
