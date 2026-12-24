#!/bin/bash
set -euo pipefail
journalctl -u falco-modern-bpf --no-pager | grep 'file=/etc/shadow' | grep 'k8s_ns_name=prod' | tail -1 > /opt/alert.txt
