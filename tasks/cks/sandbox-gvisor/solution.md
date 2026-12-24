# Run an application that you do not trust in gVisor

Normal containers share the kernel of the node. A hole in the kernel can let one out. gVisor puts its own small kernel between the container and the node.

Run every command on `lab-cp`.

## 1. Create the RuntimeClass

```bash
kubectl apply -f - <<'EOF'
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: gvisor
handler: runsc
EOF
```

`name` is what the Pods use. `handler` is the name in the configuration of containerd. A RuntimeClass has no `spec` and no namespace.

## 2. Use it in plugin

```bash
kubectl edit deployment plugin -n lab
```

In `spec.template.spec`, next to `containers`, add:

```yaml
      runtimeClassName: gvisor
```

The same with one command:

```bash
kubectl patch deployment plugin -n lab -p '{"spec": {"template": {"spec": {"runtimeClassName": "gvisor"}}}}'
```

## 3. Confirm

```bash
kubectl rollout status deployment plugin -n lab
kubectl exec -n lab deploy/plugin -- uname -r
kubectl exec -n lab deploy/site -- uname -r
```

The first kernel has `gvisor` in its name. The second is the one of the node.

## Good to know

- If the handler does not exist on the node, the Pod stays in `ContainerCreating`. The reason is in `kubectl describe pod`.
- If only some nodes have the runtime, use `scheduling.nodeSelector` in the RuntimeClass. Its Pods then go only to those nodes.
- gVisor is slower with many system calls, and some programs do not work there. Use it for the code you do not trust.
- Kata Containers has the same goal in another way: each Pod gets a small virtual machine.

## Read more

- [Runtime Class](https://kubernetes.io/docs/concepts/containers/runtime-class/)
