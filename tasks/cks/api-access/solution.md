# Close the API server to strangers

A request without a credential is not refused at once. It gets the user `system:anonymous` and the group `system:unauthenticated`. What it can do depends on the bindings, as for everybody else.

Run every command on `lab-cp`.

## 1. Find the binding

```bash
kubectl get clusterrolebindings,rolebindings -A -o wide | grep -E 'system:(anonymous|unauthenticated)'
```

There are three:

- `system:public-info-viewer` comes with Kubernetes. It allows `/livez`, `/readyz` and `/version`
- `kubeadm:bootstrap-signer-clusterinfo` is from kubeadm, for the nodes that join
- `monitoring` gives `view` to the ServiceAccount `agent`, and also to `system:unauthenticated`. This is the problem

## 2. Take the group out

```bash
kubectl edit clusterrolebinding monitoring
```

In `subjects`, delete the three lines of the group, and keep the ServiceAccount:

```yaml
- apiGroup: rbac.authorization.k8s.io
  kind: Group
  name: system:unauthenticated
```

Or create the binding again, only with the ServiceAccount:

```bash
kubectl delete clusterrolebinding monitoring
kubectl create clusterrolebinding monitoring --clusterrole=view --serviceaccount=monitoring:agent
```

## 3. Turn on NodeRestriction

First make a copy, outside the folder of the manifests:

```bash
sudo cp /etc/kubernetes/manifests/kube-apiserver.yaml /root/
sudo vi /etc/kubernetes/manifests/kube-apiserver.yaml
```

Add `NodeRestriction` to the flag that is already there:

```yaml
    - --enable-admission-plugins=NamespaceLifecycle,NodeRestriction
```

Or without an editor:

```bash
sudo sed -i 's/--enable-admission-plugins=.*/--enable-admission-plugins=NamespaceLifecycle,NodeRestriction/' /etc/kubernetes/manifests/kube-apiserver.yaml
```

The kubelet starts the API server again. For up to a minute, `kubectl` says `connection refused`.

## 4. Confirm

```bash
curl -k https://lab-cp:6443/api/v1/pods
curl -k https://lab-cp:6443/livez
kubectl auth can-i list pods -A --as=system:serviceaccount:monitoring:agent
kubectl label node lab-w1 node-restriction.kubernetes.io/test=yes --dry-run=server --as=system:node:lab-w1 --as-group=system:nodes
```

The first answers `403`, the second `ok` and the third `yes`. The last one ends with `is not allowed to modify labels`.

## Good to know

- `401` means that the API server does not know who you are. `403` means that it knows, and says no. An anonymous request has a user, so it gets `403`.
- `--anonymous-auth=false` refuses every anonymous request, also the health checks of the kubelet. It then stops the API server again and again.
- If the API server does not start, look for the reason with `sudo crictl ps -a` and `sudo crictl logs <container>`.
- With `NodeRestriction`, a kubelet can change only its own node and the Pods that run there. Labels with `node-restriction.kubernetes.io/` are only for administrators.
- `--authorization-mode` must never have `AlwaysAllow`. kubeadm uses `Node,RBAC`.

## Read more

- [Controlling Access to the Kubernetes API](https://kubernetes.io/docs/concepts/security/controlling-access/)
- [Admission Controllers: NodeRestriction](https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/#noderestriction)
