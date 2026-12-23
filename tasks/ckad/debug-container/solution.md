# Look inside a container without a shell

`kubectl exec` runs a program that is already in the image, and this one has almost none. `kubectl debug` adds a second container to the Pod that runs, with an image that you choose. This is an ephemeral container.

Run every command on `lab-cp`.

## 1. See the problem

```bash
kubectl exec -n ops tracker -- cat /data/ticket
```

It fails with `executable file not found`.

## 2. Add a debug container

```bash
kubectl debug -n ops tracker -it --image=busybox:1.37 --target=tracker -- sh
```

`--target` is the name of the container you want to see. The new one then shares its processes. If there is no prompt after a few seconds, press Enter.

## 3. Read the file

In the shell of the debug container:

```bash
ps
cat /proc/1/root/data/ticket
exit
```

`ps` shows `kubectl proxy` with the number 1: it is the program of `tracker`. Each container has its own files, but `/proc/1/root` is the way to the files of process 1.

## 4. Write the number

Put the number you saw in the place of `NUMBER`:

```bash
echo NUMBER | sudo tee /opt/ticket.txt
```

## Good to know

- An ephemeral container can not be removed. It stays in the Pod, stopped, until the Pod goes away. `kubectl describe pod tracker -n ops` shows it.
- Without `--target`, the new container has the same network as the others, but does not see their processes.
- For a Pod that stops as soon as it starts, make a copy with another command: `kubectl debug <pod> -it --copy-to=copy --container=<container> -- sh`. The image must have a shell.
- `kubectl debug node/lab-w1 -it --image=busybox:1.37` opens a Pod on the node, with its files in `/host`.
- Images without a shell are common, because they are small and leave less to attack.

## Read more

- [Debug Running Pods](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/)
- [Ephemeral Containers](https://kubernetes.io/docs/concepts/workloads/pods/ephemeral-containers/)
