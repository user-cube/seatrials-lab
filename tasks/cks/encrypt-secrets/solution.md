# Encrypt the Secrets in etcd

A Secret is only encoded in base64, and that is not encryption. Who can read etcd, or its backup, can read every Secret. The API server can encrypt them before it writes.

Run every command on `lab-cp`.

## 1. See the problem

```bash
kubectl exec -n kube-system etcd-lab-cp -- etcdctl --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/healthcheck-client.crt --key=/etc/kubernetes/pki/etcd/healthcheck-client.key get /registry/secrets/vault/db
```

The word `orange` is there.

## 2. Correct the file

```bash
sudo cat /etc/kubernetes/enc/config.yaml
sudo vi /etc/kubernetes/enc/config.yaml
```

The API server writes with the first provider of the list, and `identity` means without encryption. Put `aescbc` first, and keep the same key:

```yaml
    providers:
      - aescbc:
          keys:
            - name: key1
              secret: ...
      - identity: {}
```

Or without an editor:

```bash
sudo yq -i '.resources[0].providers |= reverse' /etc/kubernetes/enc/config.yaml
```

Keep `identity` at the end. With it, the API server can still read the Secrets that are not encrypted yet.

## 3. Use the file

```bash
sudo cp /etc/kubernetes/manifests/kube-apiserver.yaml /root/
sudo vi /etc/kubernetes/manifests/kube-apiserver.yaml
```

Add the flag to the list in `command`:

```yaml
    - --encryption-provider-config=/etc/kubernetes/enc/config.yaml
```

Or without an editor:

```bash
sudo sed -i 's#^    - --allow-privileged=true#    - --encryption-provider-config=/etc/kubernetes/enc/config.yaml\n&#' /etc/kubernetes/manifests/kube-apiserver.yaml
```

The API server starts again, and that takes up to a minute. Wait until this shows the flag, and `ok`:

```bash
pgrep -af kube-apiserver | grep -o 'encryption-provider-config=[^ ]*'
kubectl get --raw /readyz
```

## 4. Write the old Secrets again

The API server encrypts only when it writes. So read every Secret, and write it back:

```bash
kubectl get secrets -A -o json | kubectl replace -f -
```

## 5. Confirm

```bash
kubectl exec -n kube-system etcd-lab-cp -- etcdctl --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/healthcheck-client.crt --key=/etc/kubernetes/pki/etcd/healthcheck-client.key get /registry/secrets/vault/db | head -c 60
kubectl get secret db -n vault -o jsonpath='{.data.word}' | base64 -d
```

In etcd, the value starts with `k8s:enc:aescbc:v1:key1`. After that it is not text, so the terminal shows strange characters. `kubectl` still shows `orange`.

## Good to know

- To make a new key: `head -c 32 /dev/urandom | base64`.
- The API server runs in a container, so it needs the folder as a volume. Here it was ready: look for `enc` in `volumes` and `volumeMounts` of the manifest.
- If the API server does not start, look for the reason with `sudo crictl ps -a` and `sudo crictl logs <container>`.
- To change the key, add the new one as the second, restart, put it first, restart, and write the Secrets again.
- The key is on the same node as etcd. A `kms` provider keeps it in another place, and that is safer.

## Read more

- [Encrypting Confidential Data at Rest](https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/)
