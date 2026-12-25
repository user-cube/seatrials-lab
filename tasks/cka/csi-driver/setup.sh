#!/bin/bash
# Installs Helm and an NFS server, and an application that waits for its volume.
set -euo pipefail
version=v4.3.3
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=6cdf79e68da335e67f615c89c9ff090ff4733dbfef5ee8fd5f93ffbdd7460656 ;;
  arm64) sum=4df87b2eb63600185b960efb3eb16524e4cc50a0165555943639fae4ca462637 ;;
esac
dir=$(mktemp -d)
curl -fsSL -o "$dir/helm.tar.gz" "https://get.helm.sh/helm-$version-linux-$arch.tar.gz"
echo "$sum  $dir/helm.tar.gz" | sha256sum -c -
tar -xzf "$dir/helm.tar.gz" -C "$dir"
install -m 755 "$dir/linux-$arch/helm" /usr/local/bin/helm
rm -r "$dir"
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq nfs-kernel-server
mkdir -p /srv/nfs
echo '/srv/nfs 10.110.0.0/24(rw,sync,no_subtree_check,no_root_squash)' > /etc/exports
systemctl enable --now nfs-kernel-server
exportfs -ra
kubectl create namespace web
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reports
  namespace: web
spec:
  replicas: 2
  selector:
    matchLabels: {app: reports}
  template:
    metadata:
      labels: {app: reports}
    spec:
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          operator: Exists
          effect: NoSchedule
      affinity:
        podAntiAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            - labelSelector:
                matchLabels: {app: reports}
              topologyKey: kubernetes.io/hostname
      containers:
        - name: nginx
          image: nginx:alpine
          volumeMounts:
            - name: files
              mountPath: /usr/share/nginx/html
      volumes:
        - name: files
          persistentVolumeClaim:
            claimName: reports
EOF
