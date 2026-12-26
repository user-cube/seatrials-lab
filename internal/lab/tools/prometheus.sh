#!/bin/bash
# Prometheus with Alertmanager, the Pushgateway and the exporters of the nodes and of Kubernetes, in the ports 30090,
# 30093 and 30091 of every node. Its configuration is in the ConfigMap prometheus-server.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/prometheus-community/helm-charts/releases/download/prometheus-31.3.1/prometheus-31.3.1.tgz
echo "4de944ff7a9db1590fbc7558e0fd453d479b660e3f7a2ce7badff63aea19d8ec  $file" | sha256sum -c -
helm install prometheus "$file" -n monitoring --create-namespace \
  --set server.persistentVolume.enabled=false --set server.service.type=NodePort --set server.service.nodePort=30090 \
  --set server.global.scrape_interval=15s --set server.global.evaluation_interval=15s \
  --set alertmanager.persistence.enabled=false --set alertmanager.service.type=NodePort --set alertmanager.service.nodePort=30093 \
  --set prometheus-pushgateway.service.type=NodePort --set prometheus-pushgateway.service.nodePort=30091
rm "$file"
