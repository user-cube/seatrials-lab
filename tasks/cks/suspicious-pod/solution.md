# Find the Pod that reads what it should not

The three Deployments look the same from the outside. Falco sees what each container does, and its alert has the name of the Pod.

## 1. Read the alerts

On `lab-w1`:

```bash
sudo journalctl -u falco-modern-bpf --no-pager | grep /etc/shadow | tail -3
```

Look at the end of the line. `k8s_ns_name` has the namespace, `prod`, and `k8s_pod_name` has the Pod. The name of the Pod starts with the name of its Deployment.

## 2. Save one alert

On `lab-w1`:

```bash
sudo journalctl -u falco-modern-bpf --no-pager | grep /etc/shadow | tail -1 | sudo tee /opt/alert.txt
```

## 3. Stop the Deployment

On `lab-cp`, with the name from the alert in the place of `NAME`:

```bash
kubectl scale deployment NAME -n prod --replicas=0
```

It changes each time you start the task.

## 4. Confirm

On `lab-cp`:

```bash
kubectl get deployments -n prod
```

One Deployment has `0/0`, and two have `1/1`. On `lab-w1`, wait some seconds, and there are no new alerts:

```bash
sleep 15
sudo journalctl -u falco-modern-bpf --no-pager --since -10s | grep /etc/shadow
```

## Good to know

- If you delete only the Pod, the Deployment makes a new one.
- If an alert has only the id of the container, `sudo crictl ps --id <id>` shows its Pod.
- In a real incident, first keep the proof: the logs, the YAML of the Pod and, if you can, the container. With a NetworkPolicy, you can isolate the Pod and look at it later.
- The rule here is `Read sensitive file untrusted`, one of the normal rules of Falco.

## Read more

- [Falco](https://falco.org/docs/)
- [Falco rules](https://falco.org/docs/concepts/rules/)
