#!/bin/bash
# podman, a program in C, and a Dockerfile with one stage.
set -euo pipefail
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -yq --no-install-recommends podman uidmap slirp4netns
mkdir -p /opt/app
cat > /opt/app/main.c <<'EOF'
#include <stdio.h>
#include <unistd.h>

int main(void) {
  printf("the application works, user %d\n", (int)getuid());
  return 0;
}
EOF
cat > /opt/app/Dockerfile <<'EOF'
FROM docker.io/library/alpine:3.22.1
RUN apk add --no-cache gcc musl-dev
COPY main.c /src/main.c
RUN gcc -static -o /app /src/main.c
CMD ["/app"]
EOF
chmod -R a+rX /opt/app
# With this build, the layers with the compiler are ready before the clock starts.
podman build -q -t app:1.0 /opt/app
podman run --rm --network none app:1.0
