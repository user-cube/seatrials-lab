#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: kyverno:background-controller:namespace-defaults
  labels:
    rbac.kyverno.io/aggregate-to-background-controller: "true"
rules:
  - apiGroups: [""]
    resources: [resourcequotas]
    verbs: [get, list, watch, create, update, patch, delete]
  - apiGroups: [networking.k8s.io]
    resources: [networkpolicies]
    verbs: [get, list, watch, create, update, patch, delete]
EOF
kubectl apply -f - <<'EOF'
apiVersion: policies.kyverno.io/v1
kind: GeneratingPolicy
metadata:
  name: namespace-defaults
spec:
  evaluation:
    synchronize:
      enabled: true
  matchConstraints:
    resourceRules:
      - apiGroups: [""]
        apiVersions: [v1]
        operations: [CREATE]
        resources: [namespaces]
  matchConditions:
    - name: has-a-team
      expression: "'team' in object.metadata.?labels.orValue({})"
  variables:
    - name: ns
      expression: object.metadata.name
    - name: quota
      expression: >-
        [{"apiVersion": dyn("v1"), "kind": dyn("ResourceQuota"),
          "metadata": dyn({"name": "team", "namespace": string(variables.ns)}),
          "spec": dyn({"hard": dyn({"pods": "10", "requests.memory": "2Gi"})})}]
    - name: network
      expression: >-
        [{"apiVersion": dyn("networking.k8s.io/v1"), "kind": dyn("NetworkPolicy"),
          "metadata": dyn({"name": "same-namespace", "namespace": string(variables.ns)}),
          "spec": dyn({"podSelector": dyn({}), "policyTypes": dyn(["Ingress"]),
            "ingress": dyn([{"from": [{"podSelector": {}}]}])})}]
  generate:
    - expression: generator.Apply(variables.ns, variables.quota)
    - expression: generator.Apply(variables.ns, variables.network)
EOF
sleep 15
kubectl create namespace scratch
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: payments
  labels:
    team: blue
EOF
sleep 10
