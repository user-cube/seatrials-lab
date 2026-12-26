#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq chrony
systemctl enable --now chrony
timedatectl set-timezone Etc/UTC
