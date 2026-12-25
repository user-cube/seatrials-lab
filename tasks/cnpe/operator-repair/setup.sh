#!/bin/bash
# A small operator for websites, which does not work, and three objects that wait for it.
set -euo pipefail
kubectl create namespace shop
kubectl create namespace operators
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: websites.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names: {plural: websites, singular: website, kind: Website}
  versions:
    - name: v1
      served: true
      storage: true
      subresources:
        status: {}
      additionalPrinterColumns:
        - {name: Replicas, type: integer, jsonPath: .spec.replicas}
        - {name: Phase, type: string, jsonPath: .status.phase}
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                replicas: {type: integer, default: 1}
            status:
              type: object
              properties:
                phase: {type: string}
EOF
kubectl wait --for=condition=Established crd/websites.platform.example.com --timeout=60s
kubectl create configmap website-operator -n operators --from-file=run.sh=/dev/stdin <<'EOF'
#!/bin/sh
# For each Website: a Deployment with the same name, and the phase in the status.
echo "I look for objects Website in the namespace $WATCH_NAMESPACE"
while true; do
  names=$(kubectl get websites -n "$WATCH_NAMESPACE" -o jsonpath='{.items[*].metadata.name}') || { sleep 5; continue; }
  [ -n "$names" ] || echo "The namespace $WATCH_NAMESPACE has no objects Website"
  for name in $names; do
    get() { kubectl get website "$name" -n "$WATCH_NAMESPACE" -o jsonpath="{$1}"; }
    if [ -n "$(get .metadata.deletionTimestamp)" ]; then
      kubectl delete deployment "$name" -n "$WATCH_NAMESPACE" --ignore-not-found || continue
      echo "I deleted what belongs to $name"
      kubectl patch website "$name" -n "$WATCH_NAMESPACE" --type merge -p '{"metadata":{"finalizers":null}}'
      continue
    fi
    if kubectl create deployment "$name" -n "$WATCH_NAMESPACE" --image=nginx:alpine --replicas="$(get .spec.replicas)" --dry-run=client -o yaml | kubectl apply -f - ; then
      [ "$(get .status.phase)" = Running ] || kubectl patch website "$name" -n "$WATCH_NAMESPACE" --subresource=status --type merge -p '{"status":{"phase":"Running"}}'
    fi
  done
  sleep 5
done
EOF
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: website-operator
  namespace: operators
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: website-operator
  namespace: shop
rules:
  - apiGroups: [platform.example.com]
    resources: [websites]
    verbs: [get, list, watch, patch]
  - apiGroups: [platform.example.com]
    resources: [websites/status]
    verbs: [get, patch]
  - apiGroups: [apps]
    resources: [deployments]
    verbs: [get, list, watch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: website-operator
  namespace: shop
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: website-operator
subjects:
  - kind: ServiceAccount
    name: website-operator
    namespace: default
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: website-operator
  namespace: operators
spec:
  selector:
    matchLabels:
      app: website-operator
  template:
    metadata:
      labels:
        app: website-operator
    spec:
      serviceAccountName: website-operator
      terminationGracePeriodSeconds: 1
      containers:
        - name: operator
          image: alpine/kubectl:1.37.4
          command: [sh, /opt/operator/run.sh]
          env:
            - name: WATCH_NAMESPACE
              value: shops
          volumeMounts:
            - name: run
              mountPath: /opt/operator
      volumes:
        - name: run
          configMap:
            name: website-operator
---
apiVersion: platform.example.com/v1
kind: Website
metadata:
  name: home
  namespace: shop
spec:
  replicas: 2
---
apiVersion: platform.example.com/v1
kind: Website
metadata:
  name: blog
  namespace: shop
spec: {}
---
apiVersion: platform.example.com/v1
kind: Website
metadata:
  name: old-sale
  namespace: shop
  finalizers: [platform.example.com/website-operator]
EOF
kubectl create deployment old-sale -n shop --image=nginx:alpine
kubectl delete website old-sale -n shop --wait=false
kubectl rollout status deployment/website-operator -n operators --timeout=180s
