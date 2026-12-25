#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq openssh-client sshpass

useradd -m -s /bin/bash ana
