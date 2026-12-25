#!/bin/bash
# Argo Rollouts, three versions of an application, and a test that a release can use.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/argoproj/argo-rollouts/releases/download/v1.11.0/install.yaml
echo "8ba1b15e22b4d1a38b12893af295fa803a925ac456aac8dda97f7149fdddcffc  $file" | sha256sum -c -
kubectl create namespace argo-rollouts
kubectl apply --server-side -n argo-rollouts -f "$file" > /dev/null
rm "$file"
plugin=kubectl-argo-rollouts
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=92df089d553c103842471212928b4f041619f0e6efbe86ebdf3f53298b6f41c6 ;;
  arm64) sum=e8eabd941bf3322368b94421afcfbedd4a1ea54330e242759a5d0ecc60892d7a ;;
esac
curl -fsSL -o /usr/local/bin/$plugin "https://github.com/argoproj/argo-rollouts/releases/download/v1.11.0/$plugin-linux-$arch"
echo "$sum  /usr/local/bin/$plugin" | sha256sum -c -
chmod 755 /usr/local/bin/$plugin
kubectl create namespace shop
# version <number> <status>: a ConfigMap with the configuration of nginx for a version of the application.
version() {
  kubectl create configmap "web-$1" -n shop --from-file=default.conf=/dev/stdin <<EOF
server {
  listen 80;
  default_type text/plain;
  location / { return $2 "web $1\\n"; }
  location /ready { return 200 "ready\\n"; }
}
EOF
}
version 1 200
version 2 200
version 3 503
kubectl wait --for=condition=Established crd/analysistemplates.argoproj.io --timeout=60s
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  selector:
    app: web
  ports:
    - port: 80
---
apiVersion: v1
kind: Service
metadata:
  name: web-canary
  namespace: shop
spec:
  selector:
    app: web
  ports:
    - port: 80
---
apiVersion: argoproj.io/v1alpha1
kind: AnalysisTemplate
metadata:
  name: answers
  namespace: shop
spec:
  args:
    - name: service
  metrics:
    - name: answers
      failureLimit: 0
      provider:
        job:
          spec:
            backoffLimit: 0
            template:
              spec:
                restartPolicy: Never
                containers:
                  - name: test
                    image: busybox:1.37
                    command: [sh, -c]
                    args:
                      - |
                        sleep 5
                        for _ in $(seq 20); do wget -q -T 2 -O - "http://{{args.service}}/" || exit 1; done
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 4
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /ready
              port: 80
            periodSeconds: 2
          volumeMounts:
            - name: conf
              mountPath: /etc/nginx/conf.d
      volumes:
        - name: conf
          configMap:
            name: web-1
EOF
kubectl rollout status deployment/argo-rollouts -n argo-rollouts --timeout=300s
kubectl rollout status deployment/web -n shop --timeout=180s
