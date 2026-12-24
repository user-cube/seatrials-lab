#!/bin/bash
set -euo pipefail
cat > /opt/app/Dockerfile <<'EOF'
FROM docker.io/library/alpine:3.22.1 AS build
RUN apk add --no-cache gcc musl-dev
COPY main.c /src/main.c
RUN gcc -static -o /app /src/main.c

FROM scratch
COPY --from=build /app /app
USER 1000
CMD ["/app"]
EOF
podman build -t app:2.0 /opt/app
rm -f /opt/app.tar
podman save --format oci-archive -o /opt/app.tar app:2.0
