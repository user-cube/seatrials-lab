#!/bin/bash
set -euo pipefail
kubectl patch networkpolicy web-access -n tidepool --type=json -p '[{"op":"replace","path":"/spec/ingress/0/from/0/podSelector/matchLabels","value":{"app":"client"}}]'
