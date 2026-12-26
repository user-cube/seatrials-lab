#!/bin/bash
set -euo pipefail
kubectl patch application cart -n argocd --type merge -p '{"spec":{"source":{"path":"cart"}}}'
kubectl patch appproject shop -n argocd --type json -p '[{"op":"add","path":"/spec/namespaceResourceWhitelist/-","value":{"group":"batch","kind":"CronJob"}}]'
dir=$(mktemp -d)
git clone -q http://git.platform/shop.git "$dir"
cd "$dir"
sed -i 's/nginx:alpine-current/nginx:alpine/' catalog/app.yaml
git commit -qam 'Use an image that exists'
git push -q
sleep 30
for a in cart catalog reports; do
  kubectl wait application/$a -n argocd --for=jsonpath='{.status.sync.status}'=Synced --timeout=180s
  kubectl wait application/$a -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=180s
done
