#!/bin/bash
# The Pods of cache ask for the token in the Pod itself, which is stronger than the ServiceAccount.
set -euo pipefail
kubectl create namespace front
kubectl create serviceaccount reporter -n front
kubectl create role reporter -n front --verb=get,list,watch --resource=pods
kubectl create rolebinding reporter -n front --role=reporter --serviceaccount=front:reporter
for app in web cache reporter; do
  image='nginx:alpine' args='[]' account=default extra='{}'
  if [ $app = cache ]; then extra='{"automountServiceAccountToken": true}'; fi
  if [ $app = reporter ]; then
    image='registry.k8s.io/kubectl:v1.37.0' args='["get", "pods", "--namespace=front", "--watch"]' account=reporter
  fi
  jq -n --arg app $app --arg image "$image" --argjson args "$args" --arg account $account --argjson extra "$extra" '{
    apiVersion: "apps/v1", kind: "Deployment", metadata: {name: $app, namespace: "front"},
    spec: {selector: {matchLabels: {app: $app}}, template: {metadata: {labels: {app: $app}},
      spec: ({serviceAccountName: $account, containers: [{name: $app, image: $image} + (if $args == [] then {} else {args: $args} end)]} + $extra)}}
  }' | kubectl apply -f -
done
for app in web cache reporter; do
  kubectl rollout status "deployment/$app" -n front --timeout=180s
done
