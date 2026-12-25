#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: policies.kyverno.io/v1
kind: ValidatingPolicy
metadata:
  name: memory-limits
spec:
  validationActions: [Audit]
  evaluation:
    background:
      enabled: true
  matchConstraints:
    namespaceSelector:
      matchExpressions:
        - key: kubernetes.io/metadata.name
          operator: NotIn
          values: [kube-system, kyverno]
    resourceRules:
      - apiGroups: [apps]
        apiVersions: [v1]
        operations: [CREATE, UPDATE]
        resources: [deployments]
  validations:
    - message: Each container needs a memory limit
      expression: >-
        object.spec.template.spec.containers.all(c,
          'memory' in c.?resources.?limits.orValue({}))
EOF
for _ in $(seq 50); do [ "$(kubectl get policyreports -n shop -o json | jq '[.items[] | select(any(.results[]; .policy == "memory-limits")) | .scope | select(.kind == "Deployment")] | length')" = 5 ] && break; sleep 3; done
kubectl get policyreports -n shop -o json |
  jq -r '.items[] | select(any(.results[]; .policy == "memory-limits" and .result == "fail")) | .scope.name' | sort -u | sudo tee /opt/not-compliant.txt
for name in $(cat /opt/not-compliant.txt); do
  kubectl set resources deployment $name -n shop --limits=memory=128Mi
  kubectl rollout status deployment/$name -n shop --timeout=120s
done
kubectl patch validatingpolicy memory-limits --type merge -p '{"spec":{"validationActions":["Deny"]}}'
sleep 10
