#!/bin/bash
# Two faults: CoreDNS answers for the wrong domain, and it has no Pods.
set -euo pipefail
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:alpine
kubectl expose deployment web -n shop --port=80
kubectl create deployment client -n shop --image=nginx:alpine
kubectl rollout status deployment/web -n shop --timeout=180s
kubectl rollout status deployment/client -n shop --timeout=180s
kubectl get configmap coredns -n kube-system -o yaml | sed 's/kubernetes cluster.local /kubernetes cluster.lan /' | kubectl replace -f -
kubectl get configmap coredns -n kube-system -o jsonpath='{.data.Corefile}' | grep -q 'kubernetes cluster.lan '
kubectl scale deployment coredns -n kube-system --replicas=0
kubectl wait pods -n kube-system -l k8s-app=kube-dns --for=delete --timeout=120s
