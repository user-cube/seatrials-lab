# Correct a manifest before it goes to the cluster

Static analysis reads the file and runs nothing. So a pipeline can find a problem before the cluster has it.

Run every command on `lab-cp`.

## 1. Read the report

```bash
kube-linter lint /opt/manifests/web.yaml
```

Each line has the name of the check at the end, and how to correct it, in `remediation`.

## 2. Change the file

```bash
sudo vi /opt/manifests/web.yaml
```

| Problem | Correction |
|---|---|
| The container is privileged | Delete `privileged: true` |
| It has the socket of containerd | Delete `containerd` in `volumeMounts` and in `volumes` |
| It can run as `root` | `runAsNonRoot: true` |
| It can write in its filesystem | `readOnlyRootFilesystem: true` |
| It has no requests or limits | Add `resources` |

`kube-linter` does not say anything about the socket, because it only knows some paths, such as the one of Docker. Read the file too, and do not trust only the tool.

The whole file, with one command:

```bash
sudo tee /opt/manifests/web.yaml > /dev/null <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: front
spec:
  replicas: 1
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: web
          image: nginxinc/nginx-unprivileged:1.29-alpine
          ports:
            - containerPort: 8080
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
            limits:
              memory: 128Mi
          securityContext:
            runAsNonRoot: true
            runAsUser: 101
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
          volumeMounts:
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: tmp
          emptyDir: {}
EOF
```

`nginx` writes in `/tmp`, so that volume stays. The user of this image is `101`.

## 3. Confirm

```bash
kube-linter lint /opt/manifests/web.yaml
kubectl create --dry-run=server -f /opt/manifests/web.yaml
```

The first command says `No lint errors found!`, and the second that the file is valid.

## Good to know

- `kube-linter checks list` shows every check. Some are off until you turn them on.
- `kubesec scan file.yaml` does something similar, and gives the file a score.
- A container with the socket of containerd or Docker can start another one with all the rights. That is the same as `root` on the node.
- Static analysis sees only the file. To refuse a bad Pod in the cluster too, use Pod Security Admission or a policy.

## Read more

- [KubeLinter](https://docs.kubelinter.io/)
- [Configure a Security Context for a Pod or Container](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/)
