#!/bin/bash
set -euo pipefail
edit /etc/kubernetes/manifests/etcd.yaml 's#/etcd/etcd-server.crt#/etcd/server.crt#'
