#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: requiredlabels
spec:
  crd:
    spec:
      names:
        kind: RequiredLabels
      validation:
        openAPIV3Schema:
          type: object
          properties:
            labels:
              type: array
              items:
                type: string
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package requiredlabels

        violation[{"msg": msg}] {
          label := input.parameters.labels[_]
          not input.review.object.metadata.labels[label]
          msg := sprintf("The label %v is missing", [label])
        }
EOF
for _ in $(seq 30); do kubectl get crd requiredlabels.constraints.gatekeeper.sh >/dev/null 2>&1 && break; sleep 1; done
kubectl wait --for=condition=Established crd/requiredlabels.constraints.gatekeeper.sh --timeout=60s
kubectl apply -f - <<'EOF'
apiVersion: constraints.gatekeeper.sh/v1beta1
kind: RequiredLabels
metadata:
  name: deployments-have-owner
spec:
  enforcementAction: deny
  match:
    kinds:
      - apiGroups: [apps]
        kinds: [Deployment]
    excludedNamespaces: [kube-system, gatekeeper-system]
  parameters:
    labels: [owner]
EOF
for _ in $(seq 40); do [ "$(kubectl get requiredlabels deployments-have-owner -o jsonpath='{.status.totalViolations}')" = 2 ] && break; sleep 3; done
kubectl get requiredlabels deployments-have-owner -o json |
  jq -r '.status.violations[] | "\(.namespace)/\(.name)"' | sort | sudo tee /opt/no-owner.txt
