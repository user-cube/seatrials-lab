#!/bin/bash
set -euo pipefail
cd /opt/tools
url=https://dl.k8s.io/release/$(cat VERSION)/bin/linux/$(dpkg --print-architecture)
for b in kubeadm kubectl kubelet; do
  sum=$(curl -fsSL "$url/$b.sha256")
  if ! echo "$sum  $b" | sha256sum -c --status; then
    echo "$b" > changed.txt
    rm "$b"
  fi
done
