#!/bin/bash
# Installs gVisor from its package. The repository keeps only the last version in its list, so the version and the
# checksum come from there.
set -euo pipefail
url=https://storage.googleapis.com/gvisor/releases
list=$(curl -fsSL "$url/dists/release/main/binary-$(dpkg --print-architecture)/Packages")
file=$(awk '$1 == "Filename:" {print $2}' <<< "$list" | tail -1)
sum=$(awk '$1 == "SHA256:" {print $2}' <<< "$list" | tail -1)
curl -fsSL -o /tmp/runsc.deb "$url/$file"
echo "$sum  /tmp/runsc.deb" | sha256sum -c -
dpkg -i /tmp/runsc.deb
rm /tmp/runsc.deb
if ! grep -q runtimes.runsc /etc/containerd/config.toml; then
  cat >> /etc/containerd/config.toml <<'EOF'

[plugins.'io.containerd.cri.v1.runtime'.containerd.runtimes.runsc]
  runtime_type = 'io.containerd.runsc.v1'
EOF
fi
systemctl restart containerd
