#!/bin/bash
# An application that lists the Services as its ServiceAccount. There are three accounts: one is for Pods,
# one can do too much, and one is right. Which one is right changes each time.
set -euo pipefail
kubectl create namespace tools
case $((RANDOM % 3)) in
  0) order=(1 2 3) ;;
  1) order=(2 3 1) ;;
  2) order=(3 1 2) ;;
esac
for n in 1 2 3; do kubectl create serviceaccount "robot-$n" -n tools; done
kubectl create role watcher -n tools --verb=get,list,watch --resource=pods
kubectl create role keeper -n tools --verb='*' --resource=services,pods
kubectl create role reader -n tools --verb=get,list,watch --resource=services
kubectl create rolebinding binding-a -n tools --role=watcher --serviceaccount="tools:robot-${order[0]}"
kubectl create rolebinding binding-b -n tools --role=keeper --serviceaccount="tools:robot-${order[1]}"
kubectl create rolebinding binding-c -n tools --role=reader --serviceaccount="tools:robot-${order[2]}"
kubectl create service clusterip store -n tools --tcp=80
kubectl create service clusterip stock -n tools --tcp=80
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory
  namespace: tools
spec:
  selector:
    matchLabels:
      app: inventory
  template:
    metadata:
      labels:
        app: inventory
    spec:
      containers:
        - name: inventory
          image: registry.k8s.io/kubectl:v1.37.0
          args: ["get", "services", "--namespace=tools", "--watch"]
EOF
for _ in $(seq 60); do
  restarts=$(kubectl get pods -n tools -l app=inventory -o jsonpath='{.items[*].status.containerStatuses[0].restartCount}')
  if [[ $restarts =~ [1-9] ]]; then exit 0; fi
  sleep 2
done
echo "inventory does not stop: $restarts" >&2
exit 1
