#!/bin/bash
set -euo pipefail
kubectl logs payments -n bank -c app --previous | grep FATAL > /opt/fatal.txt
kubectl logs payments -n bank -c proxy | grep ERROR > /opt/errors.txt
