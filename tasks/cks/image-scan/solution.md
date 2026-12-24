# Stop the images with a known vulnerability

An image has the packages of its base, also the old ones. A scanner compares their versions with a list of known vulnerabilities.

Run every command on `lab-cp`.

## 1. See the images

```bash
kubectl get deployments -n shop -o wide
```

## 2. Scan each one

```bash
for image in $(kubectl get deployments -n shop -o jsonpath='{.items[*].spec.template.spec.containers[*].image}'); do
  echo "== $image"
  trivy image --quiet --scanners vuln $image | grep CVE-2022-37434
done
```

The first time, `trivy` downloads its list of vulnerabilities, and that takes some seconds. Two images show a line with the CVE: `alpine:3.15.0` and `alpine:3.16.0`.

## 3. Write the images, and stop the Deployments

```bash
printf 'alpine:3.15.0\nalpine:3.16.0\n' | sudo tee /opt/images.txt
kubectl scale deployment cart mail -n shop --replicas=0
```

## 4. Confirm

```bash
kubectl get deployments -n shop
```

`cart` and `mail` have `0/0`, and `search` and `stock` have `1/1`.

## Good to know

- To see only the worst ones, use `--severity HIGH,CRITICAL`. With `--ignore-unfixed`, you see only the ones that a new version corrects.
- `--exit-code 1` makes `trivy` fail when it finds something. With it, a pipeline can stop a bad image before it is in the registry.
- To stop is only the first step. The real correction is a new image, with a newer base.
- A small base has fewer packages, so it has fewer vulnerabilities.

## Read more

- [Images](https://kubernetes.io/docs/concepts/containers/images/)
- [Trivy: container images](https://trivy.dev/latest/docs/target/container_image/)
