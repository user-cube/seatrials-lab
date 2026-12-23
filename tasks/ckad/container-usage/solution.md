# Find the container that uses the most memory

`kubectl top` shows the CPU and the memory in use now. For a Pod, it adds up its containers, so the Pod with the most memory does not always have the largest container.

Run every command on `lab-cp`.

## 1. Look at each container

```bash
kubectl top pods -n media --containers
```

Read the column `MEMORY(bytes)`. To see the largest first, sort by it, which is the fourth column:

```bash
kubectl top pods -n media --containers --no-headers | sort -k4 -hr
```

The first line has the Pod and the container you want. Without `--containers`, another Pod is first: its two containers together use more.

## 2. Write the file

Use the two names of the first line:

```bash
echo '<pod>/<container>' | sudo tee /opt/top-container.txt
```

Or let the commands do it:

```bash
kubectl top pods -n media --containers --no-headers | sort -k4 -hr | awk 'NR==1 {print $1 "/" $2}' | sudo tee /opt/top-container.txt
```

## 3. Confirm

```bash
cat /opt/top-container.txt
```

## Good to know

- `kubectl top` needs the metrics-server, which is already installed here. It shows the use of the last seconds, not the requests or the limits.
- `--sort-by=memory` and `--sort-by=cpu` sort the Pods. With `--containers`, they still sort by the total of each Pod.
- `-A` shows every namespace, and `-l app=encoder` only the Pods with this label.
- `kubectl top nodes` shows how full the nodes are.
- `sudo echo ... > /opt/file` fails, because the shell opens the file without `sudo`. That is why the command uses `sudo tee`.

## Read more

- [Resource metrics pipeline](https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/)
- [kubectl top](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_top/)
