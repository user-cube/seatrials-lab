#!/bin/bash
set -euo pipefail
f=/opt/legacy/app.yaml
sed -i -e 's#batch/v1beta1#batch/v1#' -e 's#policy/v1beta1#policy/v1#' -e 's#networking.k8s.io/v1beta1#networking.k8s.io/v1#' $f
yq -i '(select(.kind == "Ingress") | .spec.rules[0].http.paths[0]) = {"path": "/", "pathType": "Prefix", "backend": {"service": {"name": "web", "port": {"number": 80}}}}' $f
kubectl apply -f $f
