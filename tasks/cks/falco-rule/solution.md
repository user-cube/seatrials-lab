# Write a rule for Falco

Falco follows the system calls of the node, also the ones of the containers. A rule says which ones make an alert. Your own rules go in `/etc/falco/falco_rules.local.yaml`, because an update can replace `falco_rules.yaml`.

Run every command on `lab-w1`.

## 1. Look at a rule that is already there

```bash
sudo grep -A 22 'rule: Terminal shell in container' /etc/falco/falco_rules.yaml
```

It has the same parts as yours: `rule`, `desc`, `condition`, `output` and `priority`. `spawned_process` and `container` are macros: short names for a condition.

## 2. Write the rule

```bash
sudo vi /etc/falco/falco_rules.local.yaml
```

Add:

```yaml
- rule: Package manager in container
  desc: Somebody runs a package manager inside a container
  condition: spawned_process and container and proc.name in (apk, apt, apt-get)
  output: "PACKAGES pod=%k8s.pod.name command=%proc.cmdline"
  priority: ERROR
```

Or without an editor:

```bash
sudo tee -a /etc/falco/falco_rules.local.yaml > /dev/null <<'EOF'
- rule: Package manager in container
  desc: Somebody runs a package manager inside a container
  condition: spawned_process and container and proc.name in (apk, apt, apt-get)
  output: "PACKAGES pod=%k8s.pod.name command=%proc.cmdline"
  priority: ERROR
EOF
```

- `spawned_process` is true when a program starts
- `container` is true only inside a container, so the node makes no alerts
- In `output`, each `%` has a field. Falco puts its value there

## 3. Restart Falco

```bash
sudo systemctl restart falco
sleep 5
```

## 4. Confirm

```bash
sudo crictl exec $(sudo crictl ps -q --name shop) apk --version
sleep 2
sudo journalctl -u falco-modern-bpf --no-pager | grep PACKAGES
```

The alert has the name of the Pod and `command=apk --version`. Falco adds more fields at the end of the line.

## Good to know

- To see if a file is right, use `sudo falco --validate <file>`. Give it `falco_rules.yaml` first, since the macros are there: `sudo falco -V /etc/falco/falco_rules.yaml -V /etc/falco/falco_rules.local.yaml`.
- `sudo falco --list` shows every field, such as `%proc.name`, `%fd.name`, `%user.name` and `%container.id`.
- To change only a part of a rule of Falco, repeat its name and use `override`, such as `priority: replace`.
- The service is `falco-modern-bpf`, and `falco` is another name for it. The journal wants the first one.

## Read more

- [Falco rules](https://falco.org/docs/concepts/rules/)
- [Default macros](https://falco.org/docs/reference/rules/default-macros/)
