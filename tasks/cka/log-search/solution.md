# Find errors in the logs of a Pod

`kubectl logs` shows what a container writes to its standard output and standard error. With more than one container, say which one. After a restart, it shows only the new container, unless you ask for the previous one.

Run every command on `cka-cp`.

## 1. Look at the Pod

```bash
kubectl get pod payments -n bank
kubectl describe pod payments -n bank
```

The Pod shows `2/2` and one restart. Under the container `app`, `Last State` is `Terminated` with exit code `1`.

## 2. Read the logs of the container that stopped

The current logs of `app` have no error:

```bash
kubectl logs payments -n bank -c app
```

Add `--previous` to read the container from before the restart:

```bash
kubectl logs payments -n bank -c app --previous
```

Write the line with `FATAL` in the file:

```bash
kubectl logs payments -n bank -c app --previous | grep FATAL | sudo tee /opt/fatal.txt
```

## 3. Read the logs of the other container

```bash
kubectl logs payments -n bank -c proxy | grep ERROR | sudo tee /opt/errors.txt
```

## 4. Check the result

```bash
cat /opt/fatal.txt
wc -l /opt/errors.txt
```

The first file has one line. The second has a line for each error, and their number changes each time you start the task.

## Good to know

- `sudo` does not apply to `>`: `sudo kubectl logs ... > /opt/file` fails with `Permission denied`. Use `| sudo tee /opt/file`.
- `-f` follows the logs, `--tail=20` shows the last lines, `--since=5m` the last minutes, and `--timestamps` adds the time.
- `--all-containers --prefix` shows every container, with its name before each line.
- `kubectl logs -l app=web` reads the Pods with a label, but only the last 10 lines of each. Add `--tail=-1` for all of them.
- When the API server does not work, read the logs on the node with `sudo crictl logs`, or in `/var/log/pods`.

## Read more

- [Logging architecture](https://kubernetes.io/docs/concepts/cluster-administration/logging/)
- [Debug running Pods](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/)
