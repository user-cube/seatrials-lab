#!/bin/bash
# An application that works, a kube-proxy that no longer starts, and then a new application.
set -euo pipefail
kubectl create namespace shop
app() {
  kubectl create deployment "$1" -n shop --image=nginx:alpine
  kubectl rollout status "deployment/$1" -n shop --timeout=180s
  kubectl expose deployment "$1" -n shop --port=80
}
answers() { kubectl exec -n shop deploy/web -- wget -qO /dev/null -T 3 "http://$1" 2> /dev/null; }
app web
for _ in $(seq 30); do if answers web; then break; fi; sleep 1; done
answers web
config=$(kubectl get configmap kube-proxy -n kube-system -o yaml)
new=$(sed -E 's/^( +mode:).*$/\1 iptable/' <<< "$config")
grep -qE '^ +mode: iptable$' <<< "$new"
kubectl replace -f - <<< "$new"
kubectl delete pods -n kube-system -l k8s-app=kube-proxy --wait=true
app orders
for _ in $(seq 60); do
  if [ "$(kubectl get daemonset kube-proxy -n kube-system -o jsonpath='{.status.numberReady}')" = 0 ]; then break; fi
  sleep 1
done
answers web
if answers orders; then echo "the Service orders answers" >&2; exit 1; fi
