#!/bin/bash
set -euo pipefail
iptables-save | grep -v KUBE | iptables-restore
