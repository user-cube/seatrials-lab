# Limit a container with AppArmor

AppArmor is in the kernel of the node. It limits what a process can do, even when the process is `root`. The profile must be in the kernel of the node where the Pod runs.

## 1. Find the name of the profile

On `lab-w1`:

```bash
cat /etc/apparmor.d/deny-writes
```

The line `profile container-read-only` has the name. It is not the name of the file.

## 2. Load it

On `lab-w1`:

```bash
sudo apparmor_parser -r /etc/apparmor.d/deny-writes
sudo aa-status | grep container-read-only
```

The second command shows the name, so the kernel has the profile.

## 3. Use it in the Deployment

On `lab-cp`:

```bash
kubectl edit deployment viewer -n apps
```

In `spec.template.spec`, change `securityContext: {}` to:

```yaml
      securityContext:
        appArmorProfile:
          type: Localhost
          localhostProfile: container-read-only
```

The same with one command:

```bash
kubectl patch deployment viewer -n apps -p '{"spec": {"template": {"spec": {"securityContext": {"appArmorProfile": {"type": "Localhost", "localhostProfile": "container-read-only"}}}}}}'
```

## 4. Confirm

On `lab-cp`:

```bash
kubectl rollout status deployment viewer -n apps
kubectl exec -n apps deploy/viewer -- cat /proc/1/attr/current
kubectl exec -n apps deploy/viewer -- touch /tmp/test
```

The second command shows `container-read-only (enforce)`, and the last one says `Permission denied`.

## Good to know

- If the node does not have the profile, the Pod does not start. The reason is in `kubectl describe pod`.
- `apparmor_parser` loads a profile in `enforce` mode, unless the profile has the flag `complain`. In that mode, AppArmor allows what the profile does not mention, and writes it in the log. The `deny` rules still work.
- With more nodes, load the profile on each one that can run the Pod.
- The field is for the whole Pod or for one container. The field of the container is stronger.
- Older versions used the annotation `container.apparmor.security.beta.kubernetes.io/<container>`. Use the field.
- `RuntimeDefault` is the profile of containerd. A container gets it when you choose nothing.

## Read more

- [Restrict a Container's Access to Resources with AppArmor](https://kubernetes.io/docs/tutorials/security/apparmor/)
