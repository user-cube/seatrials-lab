# Guide

The [README](../README.md) shows how to install the tool and do a task. This page has the rest.

## Install without Homebrew

Install [Lima](https://lima-vm.io/docs/installation/) 2.0 or later and [Go](https://go.dev/doc/install) 1.27 or later, and then:

```bash
go install github.com/user-cube/seatrials-lab/cmd/seatrials@latest
```

## The nodes

Every exam uses the same two nodes: `lab-cp`, the control plane, and `lab-w1`, a worker. They have the tools of the exam hosts: `kubectl` with the alias `k` and Bash completion, `yq`, `curl`, `wget` and `man`. The prompt also shows the time, such as `[10:42:07] user@lab-cp ~ $`.

Use `sudo` for the commands that need root. `kubectl` works only for your own user, so after `sudo -i` it says `localhost:8080 was refused`.

## The tutorial

`seatrials tutorial` starts a small task on real machines, with five notes: check the task, open the solution, use a shell, check again and leave. Each one changes when you do what it says. If you close it in the middle, the same command continues it.

It belongs to no exam, so it is not in the lists, the mock exams or your results. The menu shows it first until you start your first task, and then at the end.

## Tasks and results

![The list of the CKA tasks on the left, and the details of the selected one on the right](images/list.png)

- The task list puts titles first, with the estimated time and each domain's progress. Taller terminals also show task IDs and best results below each title. `/` filters by name, title or domain, and Tab goes to the next domain. A wide terminal also shows the selected task's details and CLI shortcut.
- `seatrials cka --list` prints the tasks with your best results.
- `seatrials start <task>` starts a task by its name, without the list.
- A task has four tabs: the text, the checks, the solution and the sites that you can open. Press their number, or Tab. The solution asks first, until you solve the task, and then opens one step at a time: Enter shows the next step, and `a` shows all of them. When the task is solved, all of it shows.
- The task header shows the clock and score in two compact lines. At 110 columns or more, checks can appear beside the text; press `p` to hide or show that panel. Press `?` for keyboard shortcuts, then any key to return. These controls do not change the mock exam's navigation.
- Replacing or deleting a task lab opens a confirmation box: what is lost is in red, what stays is in green, and the button names the action. The arrows or Tab choose a button and `Enter` takes it; Cancel is the first choice. `y` confirms at once, and `Esc` cancels. Check results start with a summary and list failures before successes. If validation itself fails, any previous results are labelled as unchanged rather than presented as a new assessment.
- Mock exams keep the remaining time and task progress together, with the task list alongside the statement from 110 columns. Task titles, checks and solutions remain hidden during the exam. Ending, leaving or handing in a one-way task opens the same kind of confirmation box. The results screen puts titles first, shows points and time below them when space allows, and lists failed checks before successful ones.
- The open-lab form highlights the current field, explains its purpose and shows VM and memory estimates. Wide terminals show a configuration summary alongside it. Custom tools use a grid that adapts to the available width; Space toggles a tool and includes dependencies automatically. Use PgUp/PgDn to scroll to the summary in a small terminal. Enter submits the configuration; editing alone does not create or change machines.
- During environment setup, a full screen shows the active step, elapsed time and estimated remaining time. A ship sails to the port as the work advances. It carries at most 12 visual containers in two rows, fewer in narrow terminals. Larger cluster counts are grouped into those markers and the crane unloads them proportionally; the numeric readiness count stays exact. The ship and port keep their dimensions while the count changes. Before the cluster counts them, the estimate comes from the previous run. Small terminals show a flag in place of the port, or a plain bar. The ship also sails while a check runs. Press `d` to show or hide recent progress events (not shell logs). An overrun is labelled as taking longer than estimated, not as a frozen operation. Ctrl+C requests cancellation and waits for the operation to stop. When the work ends, the screen closes and leaves nothing in the terminal; if it fails, the steps, the error and the recent events stay there. Non-interactive output keeps its plain numbered steps.
- `seatrials --help` includes quick-start examples; `start`, `check`, `ssh` and `status` also have focused examples. `seatrials status` separates the current session, virtual machines and suggested next actions, with commands on their own lines in narrower terminals. Invalid flags point to the affected command's help without hiding the original error.
- In a terminal with 110 columns or more, the checks show next to the task and the solution. In a smaller one, they have their own tab. In a mock exam, it is the list of the tasks.
- `o` in a task opens a shell in one of its nodes, in the same window. `exit` goes back to the task. The clock keeps running.
- You can check a task as many times as you want. You get points for each part that is right.
- Some tasks are in more than one exam. They have one result, so what you solve for one is solved for the others too.
- `seatrials results` saves your best results in a file. Import it on [the website](https://seatrials.ruicoelho.dev), in the page of your exam, to see your weakest domains and what to practice next.
- `seatrials reset --progress` deletes your best results.

## What you can open

In the real exam, the browser opens only a few sites. Press `4` in a task to see them, with their links, and `1` to go back to the task. To practice as in the exam, use only those.

## The mock exam

`seatrials cka --exam` draws 10 tasks of up to 15 minutes. Each domain gets as many as its weight in the exam, and the time is the sum of the times of the tasks.

![A task of a mock exam, with the time left and the list of all the tasks](images/exam.png)

| Key | What it does |
|---|---|
| Enter | Start the clock, when a task is ready |
| `n`, `p` | Go to the next task, or to the previous one |
| `1`, `2`, `3` | Show the task, all the tasks to go to any of them, or the sites that the real exam can open |
| `o` | Open a shell in one of the nodes. `exit` goes back to the task |
| `m` | Mark a task for later |
| `e` | End the exam, and see your results |
| `x` | Leave the exam without a score, and delete its VMs |

- The results show each task with its checks, its text and its solution. When you close them, a summary stays in the terminal.
- A shell that you open with `o` closes when the time is up, so save your files before that.
- The clock stops while the tool changes to another task, for 1 to 3 minutes.
- If you close the view, the same command continues the exam. The clock of a task that you started keeps running.
- The tool keeps the VMs of a task that you leave, up to 9 GB for each task, and deletes them at the end. With `--one-way` it keeps none, and you can not go back.

## Open labs

An open lab has no task: you choose the nodes, and do what you want with them.

| Command | What you get |
|---|---|
| `seatrials open` | A screen to choose, or the open lab that you already have |
| `seatrials open --masters 1 --workers 0` | One master that also runs your Pods |
| `seatrials open --masters 3 --workers 2` | A cluster with a load balancer in front of its three masters |
| `seatrials open --masters 1 --workers 1 --empty` | Clean machines, to create the cluster yourself |
| `seatrials open --masters 1 --workers 1 --tools cks` | A cluster with the tools of an exam |
| `seatrials open --masters 1 --workers 1 --tools falco,helm` | A cluster with the tools that you choose |
| `seatrials open --kubernetes 1.36` | A cluster with an older version, to practice an upgrade |
| `seatrials open --new` | A clean lab in the place of the one that you have |
| `seatrials open --delete` | Deletes the open lab, and nothing else |

- The nodes are `open-cp1`, `open-cp2`, `open-w1` and so on. With more than one master there is also `open-lb`, the load balancer. Open a shell with `seatrials ssh open-cp1`.
- You can have 1, 3 or 5 masters, and up to 10 workers. Each node uses up to 2 GB of memory, or 3 GB with many tools, as for the CAPA and the CNPE, and the tool asks you first when they need too much of your computer.
- You have one open lab at a time, and it is not the lab of the tasks. When you start a task, the open lab stops and keeps your work. `seatrials open` brings it back.
- `--tools` takes exams, tools or both, such as `cks,helm`. The lab takes longer to create:

  | Exam | Tools |
  |---|---|
  | `cka`, `ckad` | Helm, metrics-server, a default StorageClass, and Traefik for Ingress and the Gateway API, in the port 30080 of every node |
  | `cks` | Falco, gVisor (the RuntimeClass `gvisor`), kube-bench, Trivy and bom |
  | `ckne` | Cilium with Hubble in the place of Calico, Istio, and the Gateway API. The programs `cilium` and `istioctl` |
  | `ica` | Istio, Helm and the Gateway API. The program `istioctl` |
  | `pca` | Prometheus, Alertmanager, the Pushgateway and the exporters of the nodes and of Kubernetes, with Helm |
  | `cca` | Cilium with Hubble in the place of Calico, and the Gateway API. The program `cilium` |
  | `cgoa` | Argo CD and Flux. The programs `argocd` and `flux` |
  | `capa` | Argo CD, Rollouts, Workflows and Events. The programs `argocd` and `argo`, and `kubectl argo rollouts` |
  | `kca` | Kyverno and Helm. The program `kyverno` |
  | `otca` | The OpenTelemetry Collector, which sends its traces to Jaeger |
  | `cba` | The example application of Backstage |
  | `cnpa`, `cnpe` | Argo CD, Argo Rollouts, Tekton, Crossplane, Kyverno and Prometheus, with Helm |

  One by one: `cilium`, `helm`, `metrics-server`, `storage`, `gateway-api`, `traefik`, `istio`, `falco`, `gvisor`, `kube-bench`, `trivy`, `bom`, `argocd`, `argo-rollouts`, `argo-workflows`, `argo-events`, `flux`, `tekton`, `crossplane`, `kyverno`, `prometheus`, `opentelemetry` and `backstage`.

  The LFCS has no cluster: use `--empty` for Linux machines.

- Some tools have a page. To open one in the browser of your computer, run `eval "$(seatrials env)"`, then its command, and leave it running:

  | Tool | Command | Address |
  |---|---|---|
  | Argo CD | `kubectl port-forward -n argocd svc/argocd-server 8443:443` | <https://localhost:8443>, user `admin` |
  | Argo Workflows | `kubectl port-forward -n argo svc/argo-server 2746` | <https://localhost:2746> |
  | Prometheus | `kubectl port-forward -n monitoring svc/prometheus-server 9090:80` | <http://localhost:9090> |
  | Jaeger | `kubectl port-forward -n tracing svc/jaeger 16686` | <http://localhost:16686> |
  | Backstage | `kubectl port-forward -n backstage svc/backstage 7007` | <http://localhost:7007> |

  The password of Argo CD: `argocd admin initial-password -n argocd`, in `open-cp1`. Inside the nodes, Argo CD answers in the port 30443, Argo Workflows in 30746, Prometheus in 30090, Alertmanager in 30093, the Pushgateway in 30091 and Jaeger in 30686.

- `--kubernetes` takes 1.37, 1.36 or 1.35, and gives the newest patch of it. The first lab of each version takes longer, because the tool prepares a node and keeps it.
- With `--empty` and more than one master, `open-lb` is also a clean machine: the load balancer is part of the work.

### Save a moment, and go back to it

Before something risky, such as an upgrade or an etcd restore, keep a copy of the lab:

| Command | What it does |
|---|---|
| `seatrials open --save before-upgrade` | Copies the lab as it is now. It stops for a moment, and then runs again |
| `seatrials open --restore before-upgrade` | Puts the copy in the place of your lab, as many times as you want |
| `seatrials open --saves` | Prints your copies |
| `seatrials open --delete-save before-upgrade` | Deletes a copy |

A copy stays when you make another open lab or delete it. Each one uses disk space, which grows with what changes after it.

### Break it, and repair it

`seatrials break` breaks something in your open lab and tells you only what you can see. You find the reason and repair it, as in the Troubleshooting part of the CKA.

| Command | What it does |
|---|---|
| `seatrials break` | Breaks something, or shows again what is wrong |
| `seatrials break --check` | Says if it works now |
| `seatrials break --hint` | Gives a hint, and then one more |
| `seatrials break --solution` | Explains the problem and how to repair it |
| `seatrials break --undo` | Repairs it for you |

- The lab needs a cluster that works. The problems that you did not repair yet come first, and some need a worker, or only one master.
- Many problems use an application in the namespace `tidepool`. The tool deletes it at the end.
- Your own work stays, but a part of it can stop until you repair the problem. To be safe, keep a copy first with `seatrials open --save`.

## Use kubectl from your computer

This points `kubectl` to the lab, only in that terminal:

```bash
eval "$(seatrials env)"
```

## Memory and disk

| Command | What it does |
|---|---|
| `seatrials status` | Show your task, the time, the VMs that run and the memory that they can use |
| `seatrials down` | Stop the VMs and keep your work. `seatrials up` starts the lab of the tasks again, and `seatrials open` the open lab |
| `seatrials leave` | Leave your task or mock exam, and delete its VMs. The open lab stays, and the next task still starts fast. In a task, `x` does the same |
| `seatrials reset` | Replace the lab of the tasks with a clean one |
| `seatrials delete` | Delete every VM of the tool, also the open lab and its copies. Your best results stay |

## Files and settings

### Appearance

In the home menu, press `t` to choose the colours:

- **Terminal**, the default, keeps the ones of your terminal.
- Dark: **Black**, **Sea Trials blue**, **Dracula**, **Nord**, **Gruvbox** and **Catppuccin**.
- Light: **White** and **Solarized Light**.

The whole screen shows the selected theme. Use the arrow keys or `1`–`9` to
choose, `Enter` to save, or `Esc` to cancel.
The preference applies to the TUI's
menus, tasks, checks and progress screens. It does not change normal CLI
output, the terminal's own colour settings or the SSH shell.

The preference is saved separately in `~/.seatrials/appearance.json` (or in
`SEATRIALS_HOME` when set). Delete that file to return to the terminal theme.

Everything is in `~/.seatrials`, including the VMs. Your other Lima VMs and your own kubeconfig are not touched. Set `SEATRIALS_HOME` to use another folder.

Once a day, the tool asks GitHub for the number of the newest release, and shows a note when yours is older: in the menu, and in the terminal when a command ends, with the command that updates it. It sends nothing about you or your results. Set `SEATRIALS_NO_UPDATE_CHECK=1` to turn it off.
