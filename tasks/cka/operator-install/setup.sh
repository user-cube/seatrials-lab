#!/bin/bash
# The manifests of a small operator, which are not applied. It watches the namespace in
# WATCH_NAMESPACE, and makes a Deployment and a Service for each Website in it.
set -euo pipefail
kubectl create namespace sites
mkdir -p /opt/website-operator
cat > /opt/website-operator/crds.yaml <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: websites.web.example.com
spec:
  group: web.example.com
  scope: Namespaced
  names:
    kind: Website
    plural: websites
    singular: website
    shortNames: [ws]
  versions:
    - name: v1alpha1
      served: true
      storage: true
      subresources:
        status: {}
      additionalPrinterColumns:
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
        - name: Ready
          type: integer
          jsonPath: .status.readyReplicas
      schema:
        openAPIV3Schema:
          type: object
          required: [spec]
          properties:
            spec:
              type: object
              required: [replicas, page]
              properties:
                replicas:
                  description: How many Pods serve the website.
                  type: integer
                  minimum: 1
                  maximum: 5
                page:
                  description: The page that the website shows.
                  type: object
                  required: [title]
                  properties:
                    title:
                      description: The text of the page. Only letters, numbers and spaces.
                      type: string
                      pattern: '^[A-Za-z0-9 ]+$'
            status:
              type: object
              properties:
                readyReplicas:
                  description: How many Pods are ready.
                  type: integer
EOF
cat > /opt/website-operator/operator.yaml <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: website-operator
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: website-operator
  namespace: website-operator
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: website-operator
rules:
  - apiGroups: [web.example.com]
    resources: [websites]
    verbs: [get, list]
  - apiGroups: [web.example.com]
    resources: [websites/status]
    verbs: [get, patch]
  - apiGroups: [apps]
    resources: [deployments]
    verbs: [get, create, patch]
  - apiGroups: [""]
    resources: [services]
    verbs: [get, create, patch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: website-operator
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: website-operator
subjects:
  - kind: ServiceAccount
    name: website-operator
    namespace: website-operator
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: website-operator
  namespace: website-operator
data:
  operator.sh: |
    echo "watching the namespace $WATCH_NAMESPACE"
    while true; do
      kubectl get websites -n "$WATCH_NAMESPACE" -o jsonpath='{range .items[*]}{.metadata.name}|{.metadata.uid}|{.spec.replicas}|{.spec.page.title}{"\n"}{end}' |
      while IFS='|' read -r name uid replicas title; do
        kubectl apply -n "$WATCH_NAMESPACE" -f - <<YAML | grep -v unchanged
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: $name
      ownerReferences: [{apiVersion: web.example.com/v1alpha1, kind: Website, name: $name, uid: $uid, controller: true}]
    spec:
      replicas: $replicas
      selector:
        matchLabels: {website: $name}
      template:
        metadata:
          labels: {website: $name}
        spec:
          containers:
            - name: nginx
              image: nginx:alpine
              env: [{name: TITLE, value: "$title"}]
              command: [sh, -c, 'echo "\$TITLE" > /usr/share/nginx/html/index.html && exec nginx -g "daemon off;"']
              readinessProbe:
                httpGet: {path: /, port: 80}
    ---
    apiVersion: v1
    kind: Service
    metadata:
      name: $name
      ownerReferences: [{apiVersion: web.example.com/v1alpha1, kind: Website, name: $name, uid: $uid, controller: true}]
    spec:
      selector: {website: $name}
      ports: [{port: 80}]
    YAML
        ready=$(kubectl get deployment "$name" -n "$WATCH_NAMESPACE" -o jsonpath='{.status.readyReplicas}' < /dev/null)
        kubectl patch website "$name" -n "$WATCH_NAMESPACE" --subresource=status --type=merge -p "{\"status\":{\"readyReplicas\":${ready:-0}}}" < /dev/null > /dev/null
      done
      sleep 3
    done
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: website-operator
  namespace: website-operator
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
          command: [sh, /operator/operator.sh]
          env:
            # The operator looks for Websites only in this namespace.
            - name: WATCH_NAMESPACE
              value: default
          volumeMounts:
            - name: script
              mountPath: /operator
      volumes:
        - name: script
          configMap:
            name: website-operator
EOF
chmod -R a+rX /opt/website-operator
