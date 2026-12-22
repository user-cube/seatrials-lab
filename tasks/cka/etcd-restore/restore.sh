#!/bin/bash
# Stops the control plane, keeps its state, and restores the backup.
set -euo pipefail
mkdir -p /root/manifests
mv /etc/kubernetes/manifests/*.yaml /root/manifests/
while [ -n "$(crictl ps -q --name 'etcd|kube-apiserver')" ]; do sleep 1; done

cp /var/lib/etcd/member/snap/db /opt/backup/before-restore.db
openssl dgst -sha256 -binary /var/lib/etcd/member/snap/db >> /opt/backup/before-restore.db

etcdutl snapshot restore /opt/backup/etcd.db --data-dir /var/lib/etcd-restored \
  --bump-revision 1000000000 --mark-compacted
sed -i 's#path: /var/lib/etcd$#path: /var/lib/etcd-restored#' /root/manifests/etcd.yaml
grep -q 'path: /var/lib/etcd-restored' /root/manifests/etcd.yaml
mv /root/manifests/*.yaml /etc/kubernetes/manifests/
