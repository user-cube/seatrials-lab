#!/bin/bash
# Cilium with BGP and addresses for the Services, and two applications.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
# With the address of the API server, Cilium does not wait for kube-proxy when the nodes start again.
cilium install --version 1.20.6 \
  --set k8sServiceHost=10.110.0.11 --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=kubernetes \
  --set kubeProxyReplacement=true --set bgpControlPlane.enabled=true
cilium status --wait --wait-duration 4m > /dev/null
kubectl wait --for=condition=Established --timeout=60s \
  crd/ciliumloadbalancerippools.cilium.io crd/ciliumbgpclusterconfigs.cilium.io
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2
kind: CiliumLoadBalancerIPPool
metadata:
  name: public
spec:
  blocks:
    - start: 172.20.0.10
      stop: 172.20.0.200
EOF
for app in web admin; do
  kubectl create deployment $app -n shop --image=nginx:alpine
  kubectl expose deployment $app -n shop --port=80 --type=LoadBalancer
done
kubectl label service web -n shop announce=yes
for app in web admin; do
  kubectl rollout status deployment/$app -n shop --timeout=120s
  kubectl wait service/$app -n shop --for=jsonpath='{.status.loadBalancer.ingress[0].ip}' --timeout=60s
done
