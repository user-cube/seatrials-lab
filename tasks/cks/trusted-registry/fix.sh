#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicy
metadata:
  name: trusted-registry
spec:
  failurePolicy: Fail
  matchConstraints:
    resourceRules:
      - apiGroups: [""]
        apiVersions: [v1]
        operations: [CREATE, UPDATE]
        resources: [pods]
  validations:
    - expression: >-
        object.spec.containers.all(c, c.image.startsWith('registry.k8s.io/'))
        && (!has(object.spec.initContainers)
        || object.spec.initContainers.all(c, c.image.startsWith('registry.k8s.io/')))
      message: only images from registry.k8s.io are allowed
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicyBinding
metadata:
  name: trusted-registry
spec:
  policyName: trusted-registry
  validationActions: [Deny]
  matchResources:
    namespaceSelector:
      matchLabels:
        kubernetes.io/metadata.name: prod
EOF
for _ in $(seq 30); do
  if ! kubectl run test -n prod --image=nginx --dry-run=server > /dev/null 2>&1; then exit 0; fi
  sleep 1
done
exit 1
