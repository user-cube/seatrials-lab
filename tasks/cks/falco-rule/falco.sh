#!/bin/bash
# Falco from its package, with the driver that needs no kernel module.
set -euo pipefail
case $(dpkg --print-architecture) in
  amd64) name=x86_64 sum=cc237bf34e0886e1735bb4eb576b0a20a880f3afe158412522118f49fd260eb1 ;;
  arm64) name=aarch64 sum=c4a8f03388522d7c630a76b68690aa297833442202e2e4960c9efbae637b40c9 ;;
esac
curl -fsSL -o /tmp/falco.deb "https://download.falco.org/packages/deb/stable/falco-0.45.2-$name.deb"
echo "$sum  /tmp/falco.deb" | sha256sum -c -
# One of its rules looks for this name, which only the Pods can find. Without it, Falco stops for 20 seconds.
echo '10.96.0.1 kubernetes.default.svc.cluster.local' >> /etc/hosts
# No automatic updates of the rules, since each one starts Falco again.
FALCOCTL_ENABLED=no FALCO_FRONTEND=noninteractive FALCO_DRIVER_CHOICE=modern_ebpf DEBIAN_FRONTEND=noninteractive dpkg -i /tmp/falco.deb
rm /tmp/falco.deb
for _ in $(seq 30); do
  if curl -fs -m 2 http://127.0.0.1:8765/healthz > /dev/null; then exit 0; fi
  sleep 1
done
echo "Falco did not start" >&2
exit 1
