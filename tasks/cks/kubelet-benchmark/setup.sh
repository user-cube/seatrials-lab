#!/bin/bash
# Installs kube-bench, and opens the kubelet to requests without a credential.
set -euo pipefail
version=0.17.0
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=6cdba6e4a191beca209270b4ff8d4f49405a865532b648f29c3b97ab110567ff ;;
  arm64) sum=e711180a24be81e69dc6f18ca3f8ebeac2614b78696ffe26887d923b66a232c0 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/kube-bench.tgz" "https://github.com/aquasecurity/kube-bench/releases/download/v$version/kube-bench_${version}_linux_$arch.tar.gz"
echo "$sum  $tmp/kube-bench.tgz" | sha256sum -c -
mkdir -p /etc/kube-bench
tar xzf "$tmp/kube-bench.tgz" -C /etc/kube-bench cfg
tar xzf "$tmp/kube-bench.tgz" -C /usr/local/bin kube-bench
rm -r "$tmp"
file=/var/lib/kubelet/config.yaml
sed -i '/^  anonymous:/{n;s/false/true/}; s/^  mode: Webhook/  mode: AlwaysAllow/' $file
echo 'readOnlyPort: 10255' >> $file
chmod 644 $file
systemctl restart kubelet
for _ in $(seq 30); do
  if [ "$(curl -sk -o /dev/null -w '%{http_code}' https://127.0.0.1:10250/pods)" = 200 ]; then exit 0; fi
  sleep 2
done
echo "the kubelet still refuses requests" >&2
exit 1
