#!/bin/bash
set -euo pipefail
cat >> /etc/falco/falco_rules.local.yaml <<'EOF'
- rule: Package manager in container
  desc: Somebody runs a package manager inside a container
  condition: spawned_process and container and proc.name in (apk, apt, apt-get)
  output: "PACKAGES pod=%k8s.pod.name command=%proc.cmdline"
  priority: ERROR
EOF
systemctl restart falco
for _ in $(seq 30); do
  if curl -fs -m 2 http://127.0.0.1:8765/healthz > /dev/null; then exit 0; fi
  sleep 1
done
exit 1
