# Upgrade an application with Helm

`helm upgrade` changes the version and the values in one command. When you give it a value with `--set`, it goes back to the values of the chart for all the others, unless you ask it to keep them.

Run every command on `lab-cp`.

## 1. Look at the release

```bash
helm list -n web
helm get values portal -n web
```

The release uses `podinfo-6.16.0`, and has its own `ui.message` and `ui.color`.

## 2. Add the repository

```bash
helm repo add podinfo https://stefanprodan.github.io/podinfo
helm repo update
helm search repo podinfo/podinfo --versions | head
```

## 3. Upgrade the release

```bash
helm upgrade portal podinfo/podinfo -n web --version 6.17.0 --reset-then-reuse-values --set replicaCount=2
```

`--version` is the version of the chart. Without it, Helm takes the newest one.

## 4. Check the result

```bash
helm list -n web
helm get values portal -n web
kubectl rollout status deployment/portal-podinfo -n web
```

## Good to know

- `--reset-then-reuse-values` takes the defaults of the new chart, and then your values of the last release. `--reuse-values` keeps the defaults of the old chart too, so a new chart can miss a value that it needs.
- You can also save the values with `helm get values portal -n web -o yaml > values.yaml`, edit the file, and use `-f values.yaml`.
- `helm history portal -n web` shows the revisions, and `helm rollback portal 1 -n web` goes back to the first one.
