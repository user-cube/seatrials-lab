# Enforce the restricted level in a namespace

The Pod Security Standards have three levels: `privileged` allows everything, `baseline` blocks the known ways to get more rights, and `restricted` is the strict one. A label on the namespace turns one on.

Run every command on `lab-cp`.

## 1. Turn on the level

```bash
kubectl label namespace payments pod-security.kubernetes.io/enforce=restricted
```

The warning already says what is missing in the Pod of `api`:

```
Warning: existing pods in namespace "payments" violate the new PodSecurity enforce level "restricted:latest"
Warning: api-...: allowPrivilegeEscalation != false, unrestricted capabilities, runAsNonRoot != true, seccompProfile
```

The Pod still runs, because the level is only for new Pods. The next one would not start.

## 2. Change the Deployment

```bash
kubectl edit deployment api -n payments
```

Add the two `securityContext`, one for the Pod and one for the container:

```yaml
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: busybox
          securityContext:
            allowPrivilegeEscalation: false
            capabilities:
              drop: [ALL]
```

Or put the change in a file, and use it:

```bash
cat > restricted.yaml <<'EOF'
spec:
  template:
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: busybox
          securityContext:
            allowPrivilegeEscalation: false
            capabilities:
              drop: [ALL]
EOF
kubectl patch deployment api -n payments --patch-file restricted.yaml
```

| Field | Where | Why |
|---|---|---|
| `runAsNonRoot: true` | Pod or container | The level refuses `root` |
| `runAsUser: 1000` | Pod or container | The image uses `root`, so choose another user |
| `seccompProfile` | Pod or container | `RuntimeDefault` or `Localhost` |
| `allowPrivilegeEscalation: false` | Container | A program can not get more rights |
| `capabilities.drop: [ALL]` | Container | No rights of `root` |

## 3. Confirm

```bash
kubectl rollout status deployment api -n payments
kubectl exec -n payments deploy/api -- id -u
kubectl run test -n payments --image=nginx --dry-run=server
```

The user is `1000`, and the last command says `violates PodSecurity "restricted:latest"`.

## Good to know

- When a Deployment has no new Pods, look at its ReplicaSet: `kubectl describe replicaset -n payments`. The Deployment itself is accepted, and its Pods are refused.
- `warn` and `audit` are the other modes. They accept the Pod, and show a warning or write it in the audit log. Use them before `enforce`.
- To see what a level would refuse, without changing anything, use `kubectl label --dry-run=server --overwrite` with the same label.
- With `runAsNonRoot` and no `runAsUser`, an image that uses `root` stays in `CreateContainerConfigError`.

## Read more

- [Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/)
- [Pod Security Admission](https://kubernetes.io/docs/concepts/security/pod-security-admission/)
