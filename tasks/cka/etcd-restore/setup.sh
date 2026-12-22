#!/bin/bash
# Saves a snapshot with an application in it, and then deletes the application.
set -euo pipefail

# The etcd tools come from the etcd container, so the versions match.
root=/run/containerd/io.containerd.runtime.v2.task/k8s.io/$(crictl ps -q --name '^etcd$' | head -1)/rootfs
install -m 755 "$root/usr/local/bin/etcdctl" "$root/usr/local/bin/etcdutl" /usr/local/bin/

kubectl create namespace shop
kubectl create configmap prices -n shop --from-literal=coffee=2 --from-literal=tea=1
kubectl create deployment web -n shop --image=nginx:alpine --replicas=2
kubectl rollout status deployment/web -n shop --timeout=120s

# With etcd stopped, its database file with a SHA-256 sum at the end is the
# same as a snapshot from "etcdctl snapshot save".
mkdir -p /opt/backup
mv /etc/kubernetes/manifests/etcd.yaml /root/etcd.yaml
while [ -n "$(crictl ps -q --name etcd)" ]; do sleep 1; done
cp /var/lib/etcd/member/snap/db /opt/backup/etcd.db
openssl dgst -sha256 -binary /var/lib/etcd/member/snap/db >> /opt/backup/etcd.db
mv /root/etcd.yaml /etc/kubernetes/manifests/etcd.yaml
etcdutl snapshot status /opt/backup/etcd.db > /dev/null

ready=0
for _ in $(seq 90); do
  if kubectl get --raw /readyz > /dev/null 2>&1; then ready=$((ready + 1)); else ready=0; fi
  if [ $ready = 5 ]; then break; fi
  sleep 1
done
kubectl delete namespace shop --timeout=120s
