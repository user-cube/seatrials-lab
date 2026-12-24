#!/bin/bash
# An audit log made for the task, with real objects in the cluster. The account and the names change each time.
set -euo pipefail
kubectl create namespace apps
kubectl create namespace vault
kubectl create secret generic cards -n vault --from-literal=word=orange
mapfile -t accounts < <(shuf -e mailer indexer exporter)
mapfile -t names < <(shuf -e node-agent node-helper)
bad=${accounts[0]} left=${names[0]} normal=${names[1]}
for name in mailer indexer exporter; do kubectl create serviceaccount $name -n apps; done
for name in "$left" "$normal"; do
  kubectl run "$name" -n kube-system --image=registry.k8s.io/pause:3.10 --labels=app=node
done
kubectl create clusterrolebinding "$left" --clusterrole=cluster-admin --serviceaccount="apps:$bad"
kubectl create clusterrolebinding "$normal" --clusterrole=system:node-proxier --serviceaccount=apps:exporter
mkdir -p /opt/incident
log=/opt/incident/audit.log
: > $log
minute=0 second=0
event() { # user ip verb group resource namespace name code
  second=$((second + 3 + RANDOM % 9))
  if [ $second -ge 60 ]; then second=$((second - 60)) minute=$((minute + 1)); fi
  printf '%s\t' "$(printf '2026-11-14T03:%02d:%02d.%06dZ' $minute $second $((RANDOM % 1000000)))" "$@" >> $log.tsv
  echo >> $log.tsv
}
sa=system:serviceaccount:apps
noise() {
  local name
  for _ in $(seq "$1"); do
    name=${accounts[$((RANDOM % 3))]}
    case $((RANDOM % 4)) in
      0) event "$sa:$name" 10.244.82.$((10 + RANDOM % 40)) list '' pods apps '' 200 ;;
      1) event "$sa:$name" 10.244.82.$((10 + RANDOM % 40)) get '' configmaps apps settings 200 ;;
      2) event system:kube-scheduler 10.110.0.11 update coordination.k8s.io leases kube-system kube-scheduler 200 ;;
      3) event system:node:lab-w1 10.110.0.12 get '' secrets apps "$name-config" 200 ;;
    esac
  done
}
: > $log.tsv
noise 60
event kubernetes-admin 192.168.104.1 create '' pods kube-system "$normal" 201
event kubernetes-admin 192.168.104.1 create rbac.authorization.k8s.io clusterrolebindings '' "$normal" 201
noise 40
event "$sa:${accounts[1]}" 10.244.82.21 get '' secrets vault cards 403
noise 25
event "$sa:$bad" 203.0.113.50 list '' secrets vault '' 200
event "$sa:$bad" 203.0.113.50 get '' secrets vault cards 200
noise 12
event "$sa:$bad" 203.0.113.50 create '' pods kube-system "$left" 201
event "$sa:$bad" 203.0.113.50 create rbac.authorization.k8s.io clusterrolebindings '' "$left" 201
noise 30
event "$sa:${accounts[2]}" 10.244.82.33 get '' secrets vault cards 403
noise 50
jq -cR 'split("\t") | {kind: "Event", apiVersion: "audit.k8s.io/v1", level: "Metadata", stage: "ResponseComplete",
  verb: .[3], user: {username: .[1]}, sourceIPs: [.[2]],
  objectRef: ({resource: .[5], namespace: .[6], name: .[7], apiGroup: .[4], apiVersion: "v1"} | with_entries(select(.value != ""))),
  responseStatus: {metadata: {}, code: (.[8] | tonumber)}, requestReceivedTimestamp: .[0]}' $log.tsv > $log
rm $log.tsv
chmod 644 $log
kubectl wait pod/node-agent pod/node-helper -n kube-system --for=condition=Ready --timeout=120s
