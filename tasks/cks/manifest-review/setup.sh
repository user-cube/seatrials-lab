#!/bin/bash
set -euo pipefail
case $(dpkg --print-architecture) in
  amd64) name=kube-linter-linux sum=618d299a3e2839c8ca9d86fce0db617be0fba41f0fecbbbfb7fbf1c04299fae1 ;;
  arm64) name=kube-linter-linux_arm64 sum=9c39d35252e0dcafb16b26197b9e93ba578e44eb402c3c6660fc94e08f94094f ;;
esac
curl -fsSL -o /usr/local/bin/kube-linter "https://github.com/stackrox/kube-linter/releases/download/v0.8.3/$name"
echo "$sum  /usr/local/bin/kube-linter" | sha256sum -c -
chmod 755 /usr/local/bin/kube-linter
kubectl create namespace front
mkdir -p /opt/manifests
cat > /opt/manifests/web.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: front
spec:
  replicas: 1
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: web
          image: nginxinc/nginx-unprivileged:1.29-alpine
          ports:
            - containerPort: 8080
          securityContext:
            privileged: true
          volumeMounts:
            - name: tmp
              mountPath: /tmp
            - name: containerd
              mountPath: /run/containerd/containerd.sock
      volumes:
        - name: tmp
          emptyDir: {}
        - name: containerd
          hostPath:
            path: /run/containerd/containerd.sock
EOF
