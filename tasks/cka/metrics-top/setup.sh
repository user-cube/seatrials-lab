#!/bin/bash
# Installs the metrics-server with two faults: it reaches the kubelets by their host names, which the Pods
# can not resolve, and it checks their certificates, which kubeadm does not sign for their addresses.
# One of three Pods in batch uses CPU, and which one changes each time.
set -euo pipefail
version=v0.9.2
curl -fsSL "https://github.com/kubernetes-sigs/metrics-server/releases/download/$version/components.yaml" |
  sed 's/--kubelet-preferred-address-types=.*/--kubelet-preferred-address-types=Hostname/' |
  kubectl apply -f -
kubectl get deployment metrics-server -n kube-system -o jsonpath='{.spec.template.spec.containers[0].args}' | grep -q 'address-types=Hostname"'

busy=$(( RANDOM % 3 + 1 ))
kubectl create namespace batch
for i in 1 2 3; do
  if [ $i = $busy ]; then work='while :; do :; done'; else work='while :; do sleep 1; done'; fi
  kubectl apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: report-$i
  namespace: batch
  labels:
    app: report
spec:
  containers:
    - name: report
      image: busybox:1.37
      command: ["sh", "-c", "$work"]
      resources:
        requests:
          cpu: 50m
        limits:
          cpu: 300m
EOF
done
kubectl wait pods -n batch -l app=report --for=condition=Ready --timeout=180s
kubectl wait pods -n kube-system -l k8s-app=metrics-server --for=jsonpath='{.status.phase}'=Running --timeout=180s
