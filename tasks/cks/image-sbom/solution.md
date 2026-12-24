# Find a package with an SBOM

`bom` is the SBOM tool of the Kubernetes project. It reads an image from the registry, and writes the list of its packages in the SPDX format.

Run every command on `lab-cp`.

## 1. See the images

```bash
kubectl get deployment tools -n build -o wide
```

## 2. Make an SBOM of each one

```bash
cd
for v in 3.20.3 3.21.3 3.22.1; do
  bom generate --image docker.io/library/alpine:$v --format json --output $v.json 2> /dev/null
  echo "$v: $(jq -r '.packages[] | select(.name == "libcrypto3") | .versionInfo' $v.json | sort -u)"
done
```

`alpine:3.21.3` has the version `3.3.3-r0`. `bom` reads the image for every kind of processor, so the package is in the file more than once.

## 3. Save the file

```bash
sudo cp 3.21.3.json /opt/sbom.json
```

## 4. Remove the container

```bash
kubectl edit deployment tools -n build
```

In `spec.template.spec.containers`, delete the container with the image `alpine:3.21.3`: from its `- command` to the line before the next one. Its name changes each time you start the task.

The same without an editor:

```bash
kubectl get deployment tools -n build -o json | jq 'del(.spec.template.spec.containers[] | select(.image == "alpine:3.21.3"))' | kubectl replace -f -
```

## 5. Confirm

```bash
kubectl rollout status deployment tools -n build
kubectl get deployment tools -n build -o wide
```

Two images are left, `alpine:3.20.3` and `alpine:3.22.1`.

## Good to know

- `bom document outline <file>` shows the SBOM as a tree. `--format tag-value` writes it as text and not as JSON.
- Keep the SBOM of each image that you publish. When there is a new vulnerability, look in the files, and you know at once which images have it.
- SPDX and CycloneDX are the two common formats. `trivy image --format spdx-json` also writes one.
- The images of Kubernetes have a published SBOM for each version.

## Read more

- [bom](https://kubernetes-sigs.github.io/bom/)
- [Verify Signed Kubernetes Artifacts](https://kubernetes.io/docs/tasks/administer-cluster/verify-signed-artifacts/)
