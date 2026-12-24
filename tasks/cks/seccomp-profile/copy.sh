#!/bin/bash
set -euo pipefail
mkdir -p /var/lib/kubelet/seccomp/profiles
cp /opt/profiles/no-chmod.json /var/lib/kubelet/seccomp/profiles/
