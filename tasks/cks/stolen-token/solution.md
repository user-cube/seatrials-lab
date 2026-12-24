# Investigate an attack in the audit log

Each line of the audit log says who asked (`user`), from where (`sourceIPs`), what (`verb` and `objectRef`) and the answer (`responseStatus.code`). So start with what you know, the Secret, and follow the account.

Run every command on `lab-cp`.

## 1. Who got the Secret

```bash
cd /opt/incident
jq -c 'select(.objectRef.name == "cards") | [.requestReceivedTimestamp, .user.username, .sourceIPs[0], .verb, .responseStatus.code]' audit.log
```

Three accounts asked for it. Two got `403`, and one got `200`. That one also asked from an address outside the cluster, `203.0.113.50`.

Write its name, the part after the last `:`, in the place of `NAME`:

```bash
echo NAME | sudo tee account.txt
```

## 2. What else it did

```bash
jq -c 'select(.sourceIPs[0] == "203.0.113.50") | [.requestReceivedTimestamp, .verb, .objectRef.resource, .objectRef.namespace, .objectRef.name, .responseStatus.code]' audit.log
```

After the Secret, it created a Pod in `kube-system` and a ClusterRoleBinding, both with the same name. That name is `node-agent` or `node-helper`, and the other one is from the administrator.

## 3. Delete them

With the name from the log in the place of `LEFT`:

```bash
kubectl get clusterrolebinding LEFT -o wide
kubectl delete pod LEFT -n kube-system
kubectl delete clusterrolebinding LEFT
```

The first command shows why it matters: the binding gives `cluster-admin` to the account.

## 4. Confirm

```bash
kubectl get pods -n kube-system | grep ^node-
kubectl get clusterrolebindings | grep ^node-
```

Only the Pod and the binding of the administrator are left.

## Good to know

- To clean is not the end. Change every Secret that the account read, because the attacker still has the values.
- The token of a Pod stops working when the Pod is deleted. A token from `kubectl create token` works until it expires, or until you delete the ServiceAccount.
- `403` in the log is useful too. Many of them from one account say that somebody is looking for a way in.
- Look also for new CronJobs, webhooks and ServiceAccounts. They are common places to leave something.

## Read more

- [Auditing](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/)
- [RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/)
