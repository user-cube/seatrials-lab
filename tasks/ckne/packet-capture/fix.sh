#!/bin/bash
set -euo pipefail
timeout 60 tcpdump -i any -nn -c 6 -w - 'udp and dst host 10.110.0.11' > /opt/capture.pcap
line=$(tcpdump -nn -r - 'src net 10.244.0.0/16' < /opt/capture.pcap | head -1)
ip=$(grep -oE '10\.244\.[0-9]+\.[0-9]+' <<< "$line" | head -1)
grep -oE '10\.110\.0\.11\.[0-9]+' <<< "$line" | cut -d. -f5 > /opt/port.txt
for p in $(crictl pods -q --namespace apps --state ready); do
  crictl inspectp "$p" | jq -r --arg ip "$ip" 'select(.status.network.ip == $ip) | .status.metadata.name'
done > /opt/pod.txt
