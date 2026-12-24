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

## Tasks and results

- `seatrials cka --list` prints the tasks with your best results.
- `seatrials start <task>` starts a task by its name, without the list.
- You can check a task as many times as you want. You get points for each part that is right.
- Some tasks are in more than one exam. They have one result, so what you solve for the CKA is solved for the CKAD and the CKS too.
- `seatrials reset --progress` deletes your best results.

## What you can open

In the real exam, the browser opens only a few sites. Press `d` in a task to see them, with their links, and press it again to go back. To practice as in the exam, use only those.

## The mock exam

`seatrials cka --exam` draws 10 tasks of up to 15 minutes. Each domain gets as many as its weight in the exam, and the time is the sum of the times of the tasks.

| Key | What it does |
|---|---|
| Enter | Start the clock, when a task is ready |
| `n`, `p` | Go to the next task, or to the previous one |
| `l` | Show all the tasks, to go to any of them |
| `m` | Mark a task for later |
| `d` | Show the sites that the real exam can open |
| `e` | End the exam, and see your score and the checks that failed |

- The clock stops while the tool changes to another task, for 1 to 3 minutes.
- If you close the view, the same command continues the exam. The clock of a task that you started keeps running.
- The tool keeps the VMs of a task that you leave, up to 9 GB for each task, and deletes them at the end. With `--one-way` it keeps none, and you can not go back.

## Use kubectl from your computer

This points `kubectl` to the lab, only in that terminal:

```bash
eval "$(seatrials env)"
```

## Memory and disk

| Command | What it does |
|---|---|
| `seatrials down` | Stop the VMs and keep your work. `seatrials up` starts them again |
| `seatrials reset` | Replace the lab with a clean one |
| `seatrials delete` | Delete every VM of the tool. Your best results stay |

## Files and settings

Everything is in `~/.seatrials`, including the VMs. Your other Lima VMs and your own kubeconfig are not touched. Set `SEATRIALS_HOME` to use another folder.

Once a day, the tool asks GitHub for the number of the newest release, and shows a note when yours is older. It sends nothing about you or your results. Set `SEATRIALS_NO_UPDATE_CHECK=1` to turn it off.
