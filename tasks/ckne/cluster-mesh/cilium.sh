#!/bin/bash
# Cilium in both clusters, with one authority for the certificates, and the application.
set -euo pipefail
export KUBECONFIG=/etc/kubernetes/clusters.conf
prepare() { # cluster, id, address of the API server
  kubectl delete pod --context "$1" -n kube-system -l k8s-app=kube-dns --force --grace-period=0
  # With the address of the API server, Cilium does not wait for kube-proxy when the nodes start again.
  cilium install --context "$1" --version 1.20.6 \
    --set k8sServiceHost="$3" --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=kubernetes \
    --set cluster.name="$1" --set cluster.id="$2" \
    --set clustermesh.useAPIServer=true --set clustermesh.config.enabled=true \
    --set clustermesh.apiserver.service.type=NodePort
}
prepare one 1 10.110.0.11
kubectl get secret cilium-ca -n kube-system --context one -o json |
  jq '{apiVersion, kind, type, data, metadata: {name: .metadata.name, namespace: .metadata.namespace, labels: .metadata.labels, annotations: .metadata.annotations}}' |
  kubectl apply --context two -f -
prepare two 2 10.110.0.12
for c in one two; do cilium status --context $c --wait --wait-duration 4m > /dev/null; done
for c in one two; do
  kubectl create namespace shop --context $c
  kubectl create service clusterip web -n shop --tcp=80 --context $c
done
kubectl create configmap web -n shop --context two --from-literal=index.html=$'web of the cluster two\n'
kubectl create deployment web -n shop --image=nginx:alpine --dry-run=client -o json |
  jq '.spec.template.spec.volumes = [{name: "page", configMap: {name: "web"}}] | .spec.template.spec.containers[0].volumeMounts = [{name: "page", mountPath: "/usr/share/nginx/html"}]' |
  kubectl apply --context two -f -
kubectl create deployment client -n shop --image=nginx:alpine --context one
kubectl rollout status deployment/web -n shop --context two --timeout=120s
kubectl rollout status deployment/client -n shop --context one --timeout=120s
