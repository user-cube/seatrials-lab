# Upgrade Istio with a second control plane

A revision is the name of one control plane. With two revisions, you move the namespaces one by one, and go back with a label if something fails.

Run every command on `lab-cp`.

## 1. See what runs now

```bash
kubectl get pods -n istio-system -L istio.io/rev
kubectl get namespaces -L istio.io/rev
istioctl x precheck
```

The last command looks for problems before an upgrade.

## 2. Install the new control plane

```bash
istioctl install -y --set profile=minimal --revision=1-31-6 -f /opt/small.yaml
kubectl get pods -n istio-system -L istio.io/rev
```

There are two `istiod` now. No application uses the new one yet. The name of a revision can not have dots.

## 3. Move shop

```bash
kubectl label namespace shop istio.io/rev=1-31-6 --overwrite
kubectl rollout restart deployment -n shop
kubectl rollout status deployment/web -n shop
kubectl rollout status deployment/api -n shop
```

The label is only for new Pods, so the restart is what changes the proxies.

## 4. Confirm

```bash
istioctl proxy-status --revision 1-31-6
istioctl proxy-status --revision 1-30-10
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://ledger.bank
```

The first list has the proxies of `shop`, with the version `1.31.6`. The second one has only `ledger`, with `1.30.10`. Without `--revision`, the command shows one control plane, and not both. The proxies talk to each other, because both control planes have the same root certificate.

## Good to know

- To go back, put the old label and restart the Pods again.
- When no namespace uses the old revision, remove it with `istioctl uninstall --revision=1-30-10`.
- `istio-injection=enabled` wins over `istio.io/rev`. Remove it from a namespace before you use revisions: `kubectl label namespace shop istio-injection-`.
- With many namespaces, use a tag: `istioctl tag set prod --revision 1-31-6`. The namespaces have the label `istio.io/rev=prod`, and you change only the tag.
- An upgrade in place is `istioctl upgrade`, or `istioctl install` with the new version and no revision. It is shorter, but every namespace moves at the same time.
- A canary can jump two minor versions, and an upgrade in place only one.

## Read more

- [Istio: Canary Upgrades](https://istio.io/latest/docs/setup/upgrade/canary/)
- [Istio: In-place Upgrades](https://istio.io/latest/docs/setup/upgrade/in-place/)
