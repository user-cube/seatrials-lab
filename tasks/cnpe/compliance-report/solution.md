# Report what does not follow a rule, and then enforce it

The same policy can report or refuse. Start with the report, so that nothing stops.

Run every command on `lab-cp`.

## 1. Create the policy, only to report

```bash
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
```

- `validationActions: [Audit]` accepts everything, and writes what fails in a report
- `c.?resources.?limits.orValue({})` gives an empty map when a container has no limits. Without this, the rule has an error

## 2. Read the reports

```bash
sleep 75
kubectl get policyreports -n shop
kubectl get policyreports -n shop -o json |
  jq -r '.items[] | select(any(.results[]; .policy == "memory-limits" and .result == "fail")) | .scope.name' | sort -u | sudo tee /opt/not-compliant.txt
```

There is one report for each object. The column `FAIL` shows the two that do not follow the rule.

## 3. Correct the applications

```bash
for name in $(cat /opt/not-compliant.txt); do
  kubectl set resources deployment $name -n shop --limits=memory=128Mi
  kubectl rollout status deployment/$name -n shop --timeout=120s
done
```

## 4. Enforce the rule

```bash
kubectl patch validatingpolicy memory-limits --type merge -p '{"spec":{"validationActions":["Deny"]}}'
sleep 10
kubectl create deployment test --image=nginx:alpine
```

Kyverno refuses the Deployment, and shows the message.

## Good to know

- A policy with `Deny` looks only at new requests. An application that already runs does not stop, but its next change fails.
- `Warn` shows a message to the person, and accepts the request.
- The reports have the same format in several tools. A dashboard can show them for the audit.
- The program `kyverno apply` tests the same policy in a pipeline, before the cluster.

## Read more

- [Kyverno: ValidatingPolicy](https://kyverno.io/docs/policy-types/validating-policy/)
- [Kyverno: Reports](https://kyverno.io/docs/guides/reports/)
