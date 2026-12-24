# Accept only images from one registry

A ValidatingAdmissionPolicy is a rule inside the API server, so it needs no other program. It has two parts: the policy says what is right, and the binding says where to use it.

Run every command on `lab-cp`.

## 1. Create the policy and the binding

```bash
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
```

- `matchConstraints` says which requests the policy looks at
- `expression` is in CEL, and must be true for the request to pass. `object` is the new Pod
- `all` is true when every container follows the rule. `has` is there because most Pods have no init containers
- The name ends with `/`. Without it, `registry.k8s.io.example.com` would pass too
- `namespaceSelector` chooses `prod`. Every namespace has the label `kubernetes.io/metadata.name` with its own name

## 2. Confirm

It takes some seconds until the API server uses the policy.

```bash
sleep 5
kubectl run test -n prod --image=nginx --dry-run=server
kubectl run test -n prod --image=registry.k8s.io/pause:3.10 --dry-run=server
kubectl run test -n dev --image=nginx --dry-run=server
```

The first one fails, with the message of the policy. The other two pass.

## Good to know

- Without a binding, a policy does nothing.
- `validationActions: [Warn]` or `[Audit]` accept the request. Use them first, to see what the rule would refuse.
- The Pods that already run stay. The policy looks only at new requests.
- For a Deployment, the cluster accepts the Deployment and refuses its Pods. The reason is in `kubectl describe replicaset`.
- `kubectl debug` adds ephemeral containers with another request. For those, add the resource `pods/ephemeralcontainers`.
- The admission plugin `ImagePolicyWebhook` asks another server if an image is allowed. To accept only signed images, you need such a server.

## Read more

- [Validating Admission Policy](https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/)
- [CEL in Kubernetes](https://kubernetes.io/docs/reference/using-api/cel/)
