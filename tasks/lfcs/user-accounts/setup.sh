#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq sudo

useradd -m -s /bin/bash tom
echo 'tom:lighthouse-1' | chpasswd
echo 'my work' > /home/tom/work.txt; chown tom: /home/tom/work.txt
echo 'tom ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/tom
chmod 440 /etc/sudoers.d/tom
