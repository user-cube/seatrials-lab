#!/bin/bash
# The name of the profile is not the name of its file.
set -euo pipefail
cat > /etc/apparmor.d/deny-writes <<'EOF'
#include <tunables/global>

profile container-read-only flags=(attach_disconnected) {
  #include <abstractions/base>

  file,
  signal (receive),

  # Refuse every write to a file.
  deny /** w,
}
EOF
apparmor_parser --skip-kernel-load --skip-cache /etc/apparmor.d/deny-writes
