#!/bin/bash
# Argo CD without its web page. It looks at Git every 20 seconds, and not every 3 minutes.
set -euo pipefail
version=v3.6.7
file=$(mktemp)
curl -fsSL -o "$file" "https://raw.githubusercontent.com/argoproj/argo-cd/$version/manifests/core-install.yaml"
echo "4ef58c3726ada9932de025ac6891cf473e2aefacfbf4d70b63a44f287947094f  $file" | sha256sum -c -
kubectl create namespace argocd
kubectl apply --server-side -n argocd -f "$file" > /dev/null
rm "$file"
kubectl patch configmap argocd-cm -n argocd --type merge -p '{"data":{"timeout.reconciliation":"20s","timeout.reconciliation.jitter":"0s"}}'
kubectl wait --for=condition=Established crd/appprojects.argoproj.io crd/applications.argoproj.io --timeout=60s
# The server creates this project, and this installation has no server.
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: AppProject
metadata:
  name: default
  namespace: argocd
spec:
  sourceRepos: ['*']
  destinations: [{server: '*', namespace: '*'}]
  clusterResourceWhitelist: [{group: '*', kind: '*'}]
EOF
kubectl rollout restart deployment/argocd-repo-server statefulset/argocd-application-controller -n argocd
for x in deployment/argocd-redis deployment/argocd-repo-server deployment/argocd-applicationset-controller statefulset/argocd-application-controller; do
  kubectl rollout status "$x" -n argocd --timeout=300s
done
