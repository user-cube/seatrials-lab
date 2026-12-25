#!/bin/bash
set -euo pipefail
kubectl patch service web -n tidepool --type=json -p '[{"op":"replace","path":"/spec/ports/0/targetPort","value":80}]'
