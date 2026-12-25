#!/bin/bash
set -euo pipefail
app
app_ready
kubectl patch service web -n tidepool --type=json -p '[{"op":"replace","path":"/spec/ports/0/targetPort","value":8080}]'
