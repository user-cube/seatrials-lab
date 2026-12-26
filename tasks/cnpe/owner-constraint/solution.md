# Refuse the applications that have no owner

A ConstraintTemplate has the logic and gives a new kind. A constraint, of that kind, says where to use it and with which values.

Run every command on `lab-cp`.

## 1. Create the template

```bash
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
```

- The name of the template is the kind, in lower case
- `input.review.object` is what somebody sends, and `input.parameters` comes from the constraint
- Each `violation` is one reason to refuse, with its message

## 2. Create the constraint

```bash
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
```

## 3. Try it

```bash
sleep 5
kubectl create deployment test -n shop --image=nginx:alpine
```

Gatekeeper refuses it, and says `The label owner is missing`.

## 4. Find the ones that exist

```bash
sleep 45
kubectl get requiredlabels deployments-have-owner -o json |
  jq -r '.status.violations[] | "\(.namespace)/\(.name)"' | sort | sudo tee /opt/no-owner.txt
```

A constraint does not stop what already runs. The audit finds it, and writes it in the `status` of the constraint.

## Good to know

- In a cluster that people use, start with `enforcementAction: dryrun` or `warn`. Change it to `deny` when the list is empty.
- The `status` has up to 20 violations by default. `totalViolations` has the real number.
- The [library of Gatekeeper](https://open-policy-agent.github.io/gatekeeper-library/website/) has templates ready to use, also this one.
- Gatekeeper can also use CEL in the template, with the engine `K8sNativeValidation`.

## Read more

- [Gatekeeper: How to use](https://open-policy-agent.github.io/gatekeeper/website/docs/howto/)
- [Gatekeeper: Audit](https://open-policy-agent.github.io/gatekeeper/website/docs/audit/)
