#!/bin/bash
# The network of the storage, and a small server on it.
set -euo pipefail
ip link add br-storage type bridge
ip addr add 172.30.0.1/24 dev br-storage
ip link set br-storage up
mkdir -p /srv/storage
echo "storage of lab-w1" > /srv/storage/index.html
# The server looks for the name of its address before it starts, and that is slow without this line.
echo '172.30.0.1 storage' >> /etc/hosts
systemd-run --unit storage --collect python3 -m http.server 8000 --bind 172.30.0.1 --directory /srv/storage
for _ in $(seq 30); do
  if curl -fs -m 2 http://172.30.0.1:8000 > /dev/null; then exit 0; fi
  sleep 1
done
echo "the server of the storage does not answer" >&2
exit 1
