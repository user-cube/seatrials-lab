#!/bin/bash
# OpenCost, and three applications. One of them, not always the same, asks for much more memory than it uses.
set -euo pipefail
kubectl create namespace opencost
kubectl create namespace shop
names=(cart catalog reports)
big=${names[RANDOM % 3]}
for name in "${names[@]}"; do
  memory=64Mi; if [ "$name" = "$big" ]; then memory=700Mi; fi
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: shop
spec:
  selector:
    matchLabels: {app: $name}
  template:
    metadata:
      labels: {app: $name}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: python:3-alpine
          command: [python3, -c, 'import time; x = bytearray(b"x" * 30 * 1024 * 1024); time.sleep(10**9)']
          resources:
            requests: {cpu: 20m, memory: $memory}
            limits: {memory: 800Mi}
EOF
done
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: opencost
  namespace: opencost
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: opencost
rules:
  - apiGroups: ["", apps, batch, storage.k8s.io, policy, autoscaling, discovery.k8s.io]
    resources: ["*"]
    verbs: [get, list, watch]
  - nonResourceURLs: [/metrics, /metrics/cadvisor]
    verbs: [get]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: opencost
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: opencost
subjects:
  - {kind: ServiceAccount, name: opencost, namespace: opencost}
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: opencost
  namespace: opencost
spec:
  selector:
    matchLabels: {app: opencost}
  template:
    metadata:
      labels: {app: opencost}
    spec:
      serviceAccountName: opencost
      containers:
        - name: opencost
          image: ghcr.io/opencost/opencost:1.122.0
          env:
            - {name: CLUSTER_ID, value: lab}
            - {name: CLOUD_PROVIDER_API_KEY, value: none}
            - {name: COLLECTOR_DATA_SOURCE_ENABLED, value: "true"}
            - {name: COLLECTOR_10M_RESOLUTION_RETENTION, value: "36"}
            - {name: CONFIG_PATH, value: /tmp}
            - {name: KUBECOST_NAMESPACE, value: opencost}
            - {name: NODE_IP, valueFrom: {fieldRef: {fieldPath: status.hostIP}}}
          resources: {requests: {cpu: 50m, memory: 100Mi}}
          ports: [{containerPort: 9003}]
          readinessProbe: {httpGet: {path: /healthz, port: 9003}, periodSeconds: 5}
---
apiVersion: v1
kind: Service
metadata:
  name: opencost
  namespace: opencost
spec:
  type: NodePort
  selector: {app: opencost}
  ports: [{port: 9003, nodePort: 30093}]
EOF
for d in shop/cart shop/catalog shop/reports opencost/opencost; do kubectl rollout status deployment/${d#*/} -n ${d%/*} --timeout=300s; done
echo "$big" > /var/lib/lab-idle
kubectl get deployments -n shop -o json | jq -cS '[.items[] | {name: .metadata.name, replicas: .spec.replicas, spec: .spec.template.spec | del(.containers[0].resources.requests.memory)}]' > /var/lib/lab-state
