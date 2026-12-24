#!/bin/bash
# Istio with Jaeger as a place for traces, and an application of four services.
set -euo pipefail
version=1.32.2
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=c227513cc33f90c84c303d50642eee987c3a9081a1a07ed8a989625503abc9e1 ;;
  arm64) sum=6c264cd9f87c89d41caedaa42b36159ceebe7d41d8110ff140779311042258db ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
istioctl install -y --set profile=minimal \
  --set 'meshConfig.extensionProviders[0].name=jaeger' \
  --set 'meshConfig.extensionProviders[0].opentelemetry.service=jaeger.tracing.svc.cluster.local' \
  --set 'meshConfig.extensionProviders[0].opentelemetry.port=4317' \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: tracing
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: jaeger
  namespace: tracing
spec:
  selector:
    matchLabels:
      app: jaeger
  template:
    metadata:
      labels:
        app: jaeger
    spec:
      containers:
        - name: jaeger
          image: jaegertracing/jaeger:2.23.0
          resources:
            limits:
              memory: 300Mi
          readinessProbe:
            httpGet:
              path: /
              port: 16686
---
apiVersion: v1
kind: Service
metadata:
  name: jaeger
  namespace: tracing
spec:
  type: NodePort
  selector:
    app: jaeger
  ports:
    - name: grpc-otlp
      port: 4317
    - name: http
      port: 16686
      nodePort: 30686
EOF
kubectl create namespace shop
kubectl label namespace shop istio-injection=enabled
cat > /usr/local/bin/traces <<'EOF'
#!/bin/bash
# Shows the last traces of Jaeger as text: a line for each span, with its time.
curl -s -G http://10.110.0.11:30686/api/v3/traces \
  --data-urlencode "query.service_name=${1:-web.shop}" \
  --data-urlencode "query.start_time_min=$(date -u -d '-1 hour' +%FT%TZ)" \
  --data-urlencode "query.start_time_max=$(date -u -d '+1 minute' +%FT%TZ)" \
  --data-urlencode query.num_traces=3 |
  jq -r '
    [.result.resourceSpans[]? | (.resource.attributes[] | select(.key == "service.name") | .value.stringValue) as $service |
      .scopeSpans[].spans[] | . + {service: $service}] | group_by(.traceId)[] |
    "trace \(.[0].traceId)", (sort_by(.startTimeUnixNano)[] |
      "  \(((.endTimeUnixNano | tonumber) - (.startTimeUnixNano | tonumber)) / 1000000 | floor) ms\t\(.service)\t\(if .kind == 3 then "asks" else "answers" end)\t\(.name | split(".")[0])"), ""'
EOF
chmod +x /usr/local/bin/traces
# web asks the other three. One of them, not always the same, is slow.
kubectl create configmap app -n shop --from-file=app.py=/dev/stdin <<'EOF'
import http.server
import os
import socketserver
import time
import urllib.request

HEADERS = ('traceparent', 'tracestate', 'x-request-id')


class App(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        time.sleep(float(os.environ['DELAY']))
        headers = {h: self.headers[h] for h in HEADERS if self.headers[h]}
        for name in os.environ['ASKS'].split():
            urllib.request.urlopen(urllib.request.Request(f'http://{name}:8080{self.path}', headers=headers)).read()
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'ok\n')

    def log_message(self, *args):
        pass


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


Server(('', 8080), App).serve_forever()
EOF
names=(prices stock reviews)
slow=${names[RANDOM % 3]}
for name in web "${names[@]}"; do
  delay=0.01; if [ "$name" = "$slow" ]; then delay=0.6; fi
  asks=''; if [ "$name" = web ]; then asks=${names[*]}; fi
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: shop
spec:
  selector:
    matchLabels:
      app: $name
  template:
    metadata:
      labels:
        app: $name
    spec:
      containers:
        - name: app
          image: python:3-alpine
          command: [python3, /app/app.py]
          env:
            - name: DELAY
              value: "$delay"
            - name: ASKS
              value: "$asks"
          volumeMounts:
            - name: app
              mountPath: /app
      volumes:
        - name: app
          configMap:
            name: app
---
apiVersion: v1
kind: Service
metadata:
  name: $name
  namespace: shop
spec:
  selector:
    app: $name
  ports:
    - name: http
      port: 8080
EOF
done
for d in tracing/jaeger shop/web shop/prices shop/stock shop/reviews; do
  kubectl rollout status deployment/${d#*/} -n ${d%/*} --timeout=180s
done
