#!/bin/bash
# podman, and a Dockerfile that runs as root and has a build argument.
set -euo pipefail
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -yq --no-install-recommends podman uidmap slirp4netns
mkdir -p /opt/site/public
echo 'Welcome to the site' > /opt/site/public/index.html
cat > /opt/site/Dockerfile <<'EOF'
FROM docker.io/library/busybox:1.37
ARG VERSION=dev
ENV VERSION=$VERSION
COPY public /www
EXPOSE 8080
CMD ["httpd", "-f", "-p", "8080", "-h", "/www"]
EOF
chmod -R a+rX /opt/site
# The base image is on the node before the clock starts.
podman pull -q docker.io/library/busybox:1.37
