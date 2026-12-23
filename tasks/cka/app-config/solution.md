# Give an application its configuration

A ConfigMap or a Secret reaches a container in two ways: as environment variables, or as files in a volume.

Run every command on `lab-cp`.

## 1. Create the Secret

```bash
kubectl create secret generic api-secret -n shop --from-literal=token=s3a-trials-42
```

`kubectl` writes the value in base64 for you. In YAML under `data`, you write it in base64 yourself. Under `stringData`, you write it as it is.

## 2. Change the Deployment

```bash
kubectl edit deployment api -n shop
```

```yaml
spec:
  template:
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          env:
            - name: MODE
              valueFrom:
                configMapKeyRef:
                  name: api-config
                  key: mode
          volumeMounts:
            - name: token
              mountPath: /etc/api
              readOnly: true
      volumes:
        - name: token
          secret:
            secretName: api-secret
            items:
              - key: token
                path: token
```

Each key of the Secret becomes a file in `mountPath`. `items` chooses the keys and their file names. Without `items`, every key becomes a file.

`envFrom` would turn every key of the ConfigMap into a variable, also `region`. `valueFrom` takes only the key you name.

## 3. Confirm

```bash
kubectl rollout status deployment/api -n shop
kubectl exec -n shop deploy/api -- printenv MODE
kubectl exec -n shop deploy/api -- cat /etc/api/token
```

A Pod that names a key or an object that does not exist stays in `CreateContainerConfigError`, or in `ContainerCreating` for a missing volume. `kubectl describe pod` says which.

## Read more

- [ConfigMaps](https://kubernetes.io/docs/concepts/configuration/configmap/)
- [Secrets](https://kubernetes.io/docs/concepts/configuration/secret/)
