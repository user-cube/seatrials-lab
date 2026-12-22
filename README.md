# Sea Trials Lab

[![Test](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/user-cube/seatrials-lab)](https://github.com/user-cube/seatrials-lab/releases)
[![License: MIT](https://img.shields.io/github/license/user-cube/seatrials-lab)](LICENSE)

Hands-on practice for two Kubernetes exams: the Certified Kubernetes Administrator (CKA) and the Certified Kubernetes Application Developer (CKAD). `seatrials` prepares a problem on a real cluster, in virtual machines on your computer, and checks your result.

![A task on the left, and a terminal with kubectl on the right](docs/images/task.png)

It is the hands-on part of [Sea Trials](https://seatrials.ruicoelho.dev), where you can also read the tasks. It is new. The CKA has tasks for its five domains. The CKAD has just started: for now, it shares 13 tasks with the CKA.

## What you need

- macOS or Linux (tested only on a Mac with Apple silicon)
- [Lima](https://lima-vm.io/docs/installation/) 2.0 or later. Homebrew installs it with the tool
- 4 GB of free memory and about 12 GB of disk
- `kubectl`, only if you want to use it from your computer

## Install

```bash
brew install user-cube/tap/seatrials
```

Without Homebrew, install Lima and [Go](https://go.dev/doc/install) 1.27 or later, and then:

```bash
go install github.com/user-cube/seatrials-lab/cmd/seatrials@latest
```

## Do a task

1. Open two terminals side by side.
2. In the first one, open the tasks of the exam. Choose one with the arrows, and press Enter to start it. It stays open with the text and the clock.

   ```bash
   seatrials cka
   ```

   If you know the name of the task, you can also start it directly: `seatrials start node-not-ready`.

3. In the second one, open a shell on a node, as in the exam, and solve the task there.

   ```bash
   seatrials ssh cka-cp
   ```

4. Press `c` in the first terminal to check the result. You get points for each part that is right, and you can check as many times as you want.

After the first check, press `s` to read the solution. Press `q` to go back to the list and choose the next task.

<img src="docs/images/check.png" width="720" alt="A solved task, with the points of each check">

The nodes have the tools of the exam hosts: `kubectl` with the alias `k` and Bash completion, `yq`, `curl`, `wget` and `man`. Use `sudo` for the commands that need root. `kubectl` works only for your own user, so after `sudo -i` it says `localhost:8080 was refused`.

You can also use `kubectl` from your computer. This points it to the lab, only in that terminal:

```bash
eval "$(seatrials env)"
```

The first start creates the VMs and the cluster, so it takes about 5 minutes. After that, a task is ready in about 2 minutes. A bar shows the progress, and it learns the times of your computer.

<img src="docs/images/start.png" width="520" alt="The progress of the first start">

## Take a mock exam

When you know the tasks, try some of them with one clock and no help:

```bash
seatrials cka --exam
```

1. The tool draws 10 tasks, and each domain gets as many as its weight in the exam. The time is the sum of the times of the tasks.
2. Press Enter when a task is ready. The clock starts, and you see the text.
3. Press `n` for the next task, and `p` for the previous one. Press `l` for the list of tasks, to go to any of them, and `m` to mark one for later. As in the real exam, you can leave a task and come back to it.
4. Press `e` to end the exam. The tool checks your work, and shows your score, the 66% that you need to pass, and the checks that failed.

There are no checks and no solutions before the end. The clock stops while the tool changes to another task, for 1 to 3 minutes. If you close the view, `seatrials cka --exam` continues the exam, but the clock of a task that you started keeps running.

Each task has its own VMs. The tool keeps the ones of a task that you leave, up to 9 GB for each task, and deletes them at the end. To save the disk space, or if you do not need to go back, use `--one-way`:

```bash
seatrials cka --exam --one-way
```

The tasks of more than 15 minutes are not in the draw. For the CKAD, use `seatrials ckad --exam`.

## Tasks

<img src="docs/images/list.png" width="620" alt="The start of the list of tasks, by domain, with your best result for each">

| Task | Domain in the CKA | Exams | Time |
|---|---|---|---|
| `kubeadm-install` | Cluster Architecture, Installation and Configuration | CKA | 30 min |
| `cluster-upgrade` | Cluster Architecture, Installation and Configuration | CKA | 25 min |
| `etcd-restore` | Cluster Architecture, Installation and Configuration | CKA | 15 min |
| `service-account-access` | Cluster Architecture, Installation and Configuration | CKA, CKAD | 6 min |
| `helm-upgrade` | Cluster Architecture, Installation and Configuration | CKA, CKAD | 7 min |
| `kustomize-overlay` | Cluster Architecture, Installation and Configuration | CKA, CKAD | 7 min |
| `operator-install` | Cluster Architecture, Installation and Configuration | CKA, CKAD | 8 min |
| `rollout-rollback` | Workloads and Scheduling | CKA, CKAD | 8 min |
| `pod-scheduling` | Workloads and Scheduling | CKA | 10 min |
| `app-config` | Workloads and Scheduling | CKA, CKAD | 10 min |
| `pod-autoscaling` | Workloads and Scheduling | CKA | 6 min |
| `node-agent` | Workloads and Scheduling | CKA | 8 min |
| `gateway-route` | Services and Networking | CKA | 8 min |
| `ingress-route` | Services and Networking | CKA, CKAD | 8 min |
| `network-policy` | Services and Networking | CKA, CKAD | 10 min |
| `service-exposure` | Services and Networking | CKA, CKAD | 10 min |
| `dns-repair` | Services and Networking | CKA | 10 min |
| `storage-class` | Storage | CKA | 6 min |
| `volume-claim` | Storage | CKA, CKAD | 12 min |
| `api-server-down` | Troubleshooting | CKA | 15 min |
| `node-not-ready` | Troubleshooting | CKA | 10 min |
| `app-start` | Troubleshooting | CKA, CKAD | 10 min |
| `probe-failures` | Troubleshooting | CKA, CKAD | 10 min |
| `metrics-top` | Troubleshooting | CKA | 12 min |
| `log-search` | Troubleshooting | CKA, CKAD | 5 min |

The CKAD shows its tasks by its own domains. A task has one result, so what you solve for one exam is solved for the other: `seatrials ckad --list` shows them.

## Commands

| Command | What it does |
|---|---|
| `cka` | Choose a task of the CKA and start it (`--list` prints the tasks and exits) |
| `cka --exam` | Take a mock exam of the CKA, or continue it (`--one-way` keeps no VMs, but you can not go back to a task) |
| `ckad` | The same for the CKAD, also with `--list` and `--exam` |
| `list [exam]` | List the tasks, with your best result for each |
| `start <task>` | Prepare a task on a clean lab and show it (`--no-tui` prints it and exits) |
| `view` | Show the current task again |
| `check` | Check the task and show the score |
| `solution [task]` | Explain how to solve a task |
| `ssh <node>` | Open a shell in `cka-cp` or `cka-w1` |
| `env` | Print the setting that points `kubectl` to the lab |
| `up` | Start the lab with a working cluster (`--empty` for two clean VMs) |
| `down` | Stop the VMs and keep the work |
| `reset` | Replace the lab with a clean one. Your best results stay |
| `reset --progress [task]` | Delete your best results, of every task or only of one, and with them the last mock exam. The lab stays |
| `version` | Print the version, and say if there is a newer one |
| `delete` | Delete every VM of this tool. Your best results stay |

Everything is in `~/.seatrials`, including the VMs. Your other Lima VMs and your own kubeconfig are not touched. Set `SEATRIALS_HOME` to use another folder.

Once a day, the tool asks GitHub for the number of the newest release, and shows a note when yours is older. It sends nothing about you or your results. Set `SEATRIALS_NO_UPDATE_CHECK=1` to turn it off.

## Contribute

New tasks need no Go code: see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)

This is an independent community project. It is not affiliated with The Linux Foundation or the CNCF, and nothing here comes from the real exam. Kubernetes and the names of the exams are trademarks of The Linux Foundation.
