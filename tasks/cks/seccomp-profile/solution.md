# Block a system call with seccomp

A program asks the kernel for everything with system calls. A seccomp profile says which ones a container can use. The kubelet reads the profiles from its own folder, `/var/lib/kubelet/seccomp`.

## 1. Put the profile in the folder of the kubelet

On `lab-w1`:

```bash
cat /opt/profiles/no-chmod.json
sudo mkdir -p /var/lib/kubelet/seccomp/profiles
sudo cp /opt/profiles/no-chmod.json /var/lib/kubelet/seccomp/profiles/
```

The profile allows everything with `SCMP_ACT_ALLOW`, except four calls. For those, the program gets an error: `SCMP_ACT_ERRNO`.

## 2. Use it in the Deployment

On `lab-cp`:

```bash
kubectl edit deployment worker -n batch
```

In `spec.template.spec`, change `securityContext: {}` to:

```yaml
      securityContext:
        seccompProfile:
          type: Localhost
          localhostProfile: profiles/no-chmod.json
```

This `securityContext` is the one of the Pod, so it is for both containers. The path starts in `/var/lib/kubelet/seccomp`.

The same with one command:

```bash
kubectl patch deployment worker -n batch -p '{"spec": {"template": {"spec": {"securityContext": {"seccompProfile": {"type": "Localhost", "localhostProfile": "profiles/no-chmod.json"}}}}}}'
```

## 3. Confirm

On `lab-cp`:

```bash
kubectl rollout status deployment worker -n batch
kubectl exec -n batch deploy/worker -c app -- chmod 700 /tmp
kubectl exec -n batch deploy/worker -c helper -- chmod 700 /tmp
```

Both say `Operation not permitted`.

## Good to know

- If the path is wrong, the container stays in `CreateContainerError`. The reason is in `kubectl describe pod`.
- `RuntimeDefault` is the profile of containerd. It blocks the dangerous calls, and needs no file. The level `restricted` of the Pod Security Standards asks for it, or for `Localhost`.
- Without a profile, the container is `Unconfined`: it can use every call. With `seccompDefault: true` in its configuration, the kubelet uses `RuntimeDefault` for those.
- `SCMP_ACT_LOG` allows the call and writes it in the log. Use it to learn what an application needs.
- AppArmor uses the name of a profile in the kernel. seccomp uses the path of a file.

## Read more

- [Restrict a Container's Syscalls with seccomp](https://kubernetes.io/docs/tutorials/security/seccomp/)
