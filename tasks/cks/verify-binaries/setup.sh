#!/bin/bash
# Copies the binaries of the node, which are the same as the published ones, and changes the last byte of one.
# Which one it is changes each time.
set -euo pipefail
mkdir -p /opt/tools
cd /opt/tools
cp /usr/bin/kubeadm /usr/bin/kubectl /usr/bin/kubelet .
kubeadm version -o short > VERSION
names=(kubeadm kubectl kubelet)
name=${names[$((RANDOM % 3))]}
size=$(stat -c %s "$name")
for byte in A B; do
  printf %s "$byte" | dd of="$name" bs=1 seek=$((size - 1)) conv=notrunc status=none
  if ! cmp -s "$name" "/usr/bin/$name"; then break; fi
done
touch -r /usr/bin/kubeadm "${names[@]}"
if cmp -s "$name" "/usr/bin/$name"; then echo "$name did not change" >&2; exit 1; fi
