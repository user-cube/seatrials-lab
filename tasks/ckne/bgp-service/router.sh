#!/bin/bash
# FRR, a router in a program.
set -euo pipefail
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -yq --no-install-recommends frr
sed -i 's/^bgpd=no/bgpd=yes/' /etc/frr/daemons
cat > /etc/frr/frr.conf <<'EOF'
frr defaults datacenter
hostname router
log syslog informational
!
router bgp 65000
 bgp router-id 10.110.0.11
 no bgp ebgp-requires-policy
 neighbor 10.110.0.12 remote-as 65010
!
EOF
systemctl restart frr
for _ in $(seq 30); do
  if vtysh -c 'show bgp summary json' 2> /dev/null | jq -e '.ipv4Unicast.peers["10.110.0.12"]' > /dev/null; then exit 0; fi
  sleep 1
done
echo "the router does not run" >&2
exit 1
