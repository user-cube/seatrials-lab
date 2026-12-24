# Correct a kubelet that fails the CIS Benchmark

The kubelet has its own API, on port 10250. It can show the Pods of the node and run commands in them. If it does not ask who you are, anybody who can reach the port controls the node.

Run every command on `lab-w1`.

## 1. Read the report

```bash
sudo kube-bench run --targets node --benchmark cis-2.0 --check 4.1.9,4.2.1,4.2.2,4.2.4
```

Below the list, `Remediations` says how to correct each check. All four are about one file, `/var/lib/kubelet/config.yaml`:

| Check | Now | It must be |
|---|---|---|
| `4.1.9` | Everybody can read the file | Only `root` can read it: `600` |
| `4.2.1` | `anonymous` has `enabled: true` | `enabled: false` |
| `4.2.2` | `authorization` has `mode: AlwaysAllow` | `mode: Webhook` |
| `4.2.4` | `readOnlyPort: 10255` | `0`, or no such line |

## 2. Change the configuration

```bash
sudo vi /var/lib/kubelet/config.yaml
```

Change these fields, and delete the line with `readOnlyPort`:

```yaml
authentication:
  anonymous:
    enabled: false
authorization:
  mode: Webhook
```

Or do the same without an editor:

```bash
sudo sed -i '/^  anonymous:/{n;s/true/false/}; s/^  mode: AlwaysAllow/  mode: Webhook/; /^readOnlyPort:/d' /var/lib/kubelet/config.yaml
```

Then correct the permissions of the file, and restart the kubelet:

```bash
sudo chmod 600 /var/lib/kubelet/config.yaml
sudo systemctl restart kubelet
```

## 3. Confirm

```bash
sudo kube-bench run --targets node --benchmark cis-2.0 --check 4.1.9,4.2.1,4.2.2,4.2.4
curl -k https://localhost:10250/pods
```

The four checks show `[PASS]`, and the kubelet says `Unauthorized`.

## Good to know

- With `Webhook`, the kubelet asks the API server if a request is allowed.
- If the kubelet does not start, the reason is in `sudo journalctl -u kubelet -e`.
- For the control plane, use `--targets master` on `lab-cp`. Most of its corrections are flags in `/etc/kubernetes/manifests/`.
- `[WARN]` is not a failure: a person has to look at that check.
- The option `--benchmark` is here because this version of kube-bench does not know Kubernetes 1.37 yet. With it, you can ignore the warning about the version.

## Read more

- [Kubelet authentication and authorization](https://kubernetes.io/docs/reference/access-authn-authz/kubelet-authn-authz/)
- [kube-bench](https://github.com/aquasecurity/kube-bench)
