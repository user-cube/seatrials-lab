# Prepare each new namespace automatically

A policy of Kyverno can also create objects. It runs when a namespace appears, and keeps the objects as the policy says.

Run every command on `lab-cp`.

## 1. Give the permission to Kyverno

```bash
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
```

The background controller creates the objects. The label adds these rules to its permissions.

## 2. Create the policy

```bash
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
kubectl get generatingpolicy namespace-defaults
```

- `matchConditions` leaves out the namespaces without the label `team`
- `generator.Apply` creates the objects of a list in a namespace
- `synchronize` puts back what somebody deletes or changes

## 3. Create the two namespaces

```bash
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
```

## 4. Confirm

```bash
kubectl get resourcequota,networkpolicy -n payments
kubectl get resourcequota,networkpolicy -n scratch
kubectl delete resourcequota team -n payments
sleep 10
kubectl get resourcequota -n payments
```

`payments` has the two objects, and the quota is there again. `scratch` has nothing.

## Good to know

- When nothing appears, read `kubectl logs -n kyverno deploy/kyverno-background-controller`. The usual reason is a permission that is missing.
- The policy works for the new namespaces. For the ones that exist, set `spec.evaluation.generateExisting.enabled: true`.
- With a quota for `requests.memory`, a Pod without a request is refused. A LimitRange gives it a default.
- The older kind, ClusterPolicy with `generate`, does the same with a normal YAML, and is deprecated.

## Read more

- [Kyverno: GeneratingPolicy](https://kyverno.io/docs/policy-types/generating-policy/)
- [Kubernetes: Resource Quotas](https://kubernetes.io/docs/concepts/policy/resource-quotas/)
