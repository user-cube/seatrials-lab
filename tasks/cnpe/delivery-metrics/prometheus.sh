#!/bin/bash
# The Prometheus Operator, and one Prometheus that reads the objects of every namespace.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/prometheus-operator/prometheus-operator/releases/download/v0.96.0/bundle.yaml
echo "c376a7be496538663958e2ac55ac726857f6b785384af9aa69f2bf4499b42be2  $file" | sha256sum -c -
kubectl create namespace monitoring
sed -i 's/namespace: default/namespace: monitoring/' "$file"
kubectl apply --server-side -n monitoring -f "$file" > /dev/null
rm "$file"
kubectl rollout status deployment/prometheus-operator -n monitoring --timeout=300s
kubectl wait --for=condition=Established crd/prometheuses.monitoring.coreos.com crd/servicemonitors.monitoring.coreos.com crd/prometheusrules.monitoring.coreos.com --timeout=60s
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: prometheus
  namespace: monitoring
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: prometheus
rules:
  - apiGroups: [""]
    resources: [services, endpoints, pods]
    verbs: [get, list, watch]
  - apiGroups: [discovery.k8s.io]
    resources: [endpointslices]
    verbs: [get, list, watch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: prometheus
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: prometheus
subjects:
  - kind: ServiceAccount
    name: prometheus
    namespace: monitoring
---
apiVersion: monitoring.coreos.com/v1
kind: Prometheus
metadata:
  name: main
  namespace: monitoring
spec:
  serviceAccountName: prometheus
  scrapeInterval: 5s
  evaluationInterval: 5s
  retention: 2h
  serviceMonitorNamespaceSelector: {}
  serviceMonitorSelector:
    matchLabels:
      prometheus: main
  ruleNamespaceSelector: {}
  ruleSelector:
    matchLabels:
      prometheus: main
  resources:
    requests:
      memory: 200Mi
---
apiVersion: v1
kind: Service
metadata:
  name: prometheus
  namespace: monitoring
spec:
  type: NodePort
  selector:
    prometheus: main
  ports:
    - port: 9090
      nodePort: 30090
EOF
