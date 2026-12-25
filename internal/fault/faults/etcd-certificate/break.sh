#!/bin/bash
set -euo pipefail
edit /etc/kubernetes/manifests/etcd.yaml 's#--cert-file=/etc/kubernetes/pki/etcd/server.crt#--cert-file=/etc/kubernetes/pki/etcd/etcd-server.crt#'
down etcd
