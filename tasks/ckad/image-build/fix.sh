#!/bin/bash
set -euo pipefail
cd /opt/site
sed -i 's/^EXPOSE/USER 1000\nEXPOSE/' Dockerfile
podman build -t site:1.4 --build-arg VERSION=1.4 .
rm -f /opt/site.tar
podman save --format oci-archive -o /opt/site.tar site:1.4
