# Record who uses the Secrets

The API server can write a line for each request: who asked, what, when and from where. The policy says which requests, and how much of each one.

Run every command on `lab-cp`.

## 1. Write the policy

```bash
sudo vi /etc/kubernetes/audit/policy.yaml
```

```yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
    resources:
      - group: ""
        resources: [secrets]
  - level: Request
    verbs: [create, update, patch, delete]
    namespaces: [prod]
    resources:
      - group: apps
        resources: [deployments]
  - level: None
```

Or without an editor:

```bash
sudo tee /etc/kubernetes/audit/policy.yaml > /dev/null <<'EOF'
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
    resources:
      - group: ""
        resources: [secrets]
  - level: Request
    verbs: [create, update, patch, delete]
    namespaces: [prod]
    resources:
      - group: apps
        resources: [deployments]
  - level: None
EOF
```

The API server uses the first rule that fits, so `None` is the last one. The level says how much it writes:

| Level | What it writes |
|---|---|
| `None` | Nothing |
| `Metadata` | Who, what and when |
| `Request` | The same, and what the client sent |
| `RequestResponse` | The same, and the answer |

For Secrets, use only `Metadata`. With the others, the log would have their content.

## 2. Turn it on

```bash
sudo cp /etc/kubernetes/manifests/kube-apiserver.yaml /root/
sudo vi /etc/kubernetes/manifests/kube-apiserver.yaml
```

Add these flags to the list in `command`:

```yaml
    - --audit-policy-file=/etc/kubernetes/audit/policy.yaml
    - --audit-log-path=/var/log/kubernetes/audit/audit.log
    - --audit-log-maxage=7
    - --audit-log-maxbackup=2
```

Or without an editor:

```bash
sudo sed -i 's#^    - --allow-privileged=true#    - --audit-policy-file=/etc/kubernetes/audit/policy.yaml\n    - --audit-log-path=/var/log/kubernetes/audit/audit.log\n    - --audit-log-maxage=7\n    - --audit-log-maxbackup=2\n&#' /etc/kubernetes/manifests/kube-apiserver.yaml
```

The API server starts again, and that takes up to a minute. Wait until this shows the flag, and `ok`:

```bash
pgrep -af kube-apiserver | grep -o 'audit-policy-file=[^ ]*'
kubectl get --raw /readyz
```

## 3. Confirm

```bash
kubectl get secret db -n prod
sudo tail -n 1 /var/log/kubernetes/audit/audit.log | jq '{level, verb, user: .user.username, objectRef}'
```

The last line has the level `Metadata`, and the name of the Secret or of the list that somebody asked for.

## Good to know

- After a change to the policy, restart the API server. It reads the file only when it starts.
- The API server runs in a container, so it needs the two folders as volumes. Here they were ready: look for `audit` in `volumes` and `volumeMounts` of the manifest.
- Each request can have more than one line, one for each stage. `omitStages: [RequestReceived]` leaves out the first.
- `--audit-log-maxsize` is the most megabytes of a file, before the API server starts a new one.
- If the API server does not start, look for the reason with `sudo crictl ps -a` and `sudo crictl logs <container>`.

## Read more

- [Auditing](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/)
