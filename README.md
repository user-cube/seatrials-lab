# Sea Trials Lab

[![Test](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/user-cube/seatrials-lab)](https://github.com/user-cube/seatrials-lab/releases)
[![License: MIT](https://img.shields.io/github/license/user-cube/seatrials-lab)](LICENSE)

Hands-on practice for the CKA, CKAD, CKS, CKNE, ICA, CNPE and LFCS exams. `seatrials` prepares a problem on a real Kubernetes cluster, or on Linux without one for the LFCS, in virtual machines on your computer, and checks your result.

![A task with its statement on the left and validation results on the right](docs/images/task.png)

The screenshots and interface tour below use illustrative progress rendered by the app; they are not recordings of a live cluster.

It is part of [Sea Trials](https://seatrials.ruicoelho.dev), where you can read every task for the [CKA](https://seatrials.ruicoelho.dev/cka-tasks), the [CKAD](https://seatrials.ruicoelho.dev/ckad-tasks), the [CKS](https://seatrials.ruicoelho.dev/cks-tasks), the [CKNE](https://seatrials.ruicoelho.dev/ckne-tasks), the [ICA](https://seatrials.ruicoelho.dev/ica-tasks), the [CNPE](https://seatrials.ruicoelho.dev/cnpe-tasks) and the [LFCS](https://seatrials.ruicoelho.dev/lfcs-tasks).

> [!IMPORTANT]
> Only the CKA is in review now. The other exams are **experimental**: they are at an early stage, and their tasks can contain several mistakes. The tool marks them. If something looks wrong, check the solution of the task and the official documentation, and [open an issue](https://github.com/user-cube/seatrials-lab/issues).

## Install

```bash
brew install user-cube/tap/seatrials
```

You need macOS or Linux, 4 GB of free memory and about 12 GB of disk. It is tested only on a Mac with Apple silicon. Without Homebrew, see [the guide](docs/guide.md#install-without-homebrew).

## Start here

```bash
seatrials
```

It opens a menu. The first time, choose the **tutorial**: a small task that shows how the tool works, with a note that says what to do next. It takes about 10 minutes, most of them to create the machines, and does not count in your results.

Later, use the menu to continue what you were doing, choose an exam, take a mock exam or start your own lab. Everything in it also has its own command, below. For the tutorial, it is `seatrials tutorial`.

![The menu, with a task in progress, the exams with the number of tasks solved, the mock exam and the open lab](docs/images/menu.png)

Press **t** in the menu to choose the colours: the ones of your terminal, or one of 8 themes, such as Sea Trials blue, Dracula, Nord or Solarized Light. Preview with the arrows, save with Enter or cancel with Esc.

A quick interface tour: the home menu, task picker, task, checks and open-lab configuration:

![An illustrative tour of the Sea Trials terminal interface](docs/images/ui-tour.gif)

## Do a task

1. Choose a task, and press Enter to start it. The first time takes about 5 minutes, and then about 2.

   ```bash
   seatrials cka
   ```

2. In a second terminal, open a shell on the node and solve the task there.

   ```bash
   seatrials ssh lab-cp
   ```

   With only one terminal, press `o` in the task instead. `exit` goes back to it.

3. Press `c` in the first terminal to check your work. Then `3` shows the solution, one step at a time, and `n` starts the next task when this one is solved.

   ![A task after a check: two of four checks passed, with failed checks shown first](docs/images/checks.png)

   On a wide terminal, checks appear beside the task; **p** hides or shows that panel. Press **?** for keyboard shortcuts.

4. When you finish, press `x` to delete the machines. Your best results stay. To stop the machines and keep your work, use `seatrials down`.

The other exams work the same way, and are experimental: `seatrials ckad`, `cks`, `ckne`, `ica`, `cnpe` and `lfcs`.

## Take a mock exam

Ten tasks, one clock, and no help until the end. Then you see your score, and the checks and the solution of each task:

```bash
seatrials cka --exam
```

![Illustrative mock-exam results, with task titles, points, times and the selected task's checks](docs/images/results.png)

## Open labs

Your own machines, without a task. This asks what you want:

```bash
seatrials open
```

![Open-lab configuration with a summary of nodes, tools and estimated memory](docs/images/open.png)

- **Nodes:** 1, 3 or 5 masters, and up to 10 workers. With more than one master, there is a load balancer too.
- **Cluster:** ready to use, or empty machines to create it yourself with `kubeadm`.
- **Version:** Kubernetes 1.37, 1.36 or 1.35. Start with an older one to practice an upgrade.
- **Tools:** the ones of an exam, such as Falco and Trivy for the CKS or Argo CD and Flux for the CGOA, or your own choice. Every exam of the Golden Kubestronaut has its tools, except the LFCS, which needs only empty machines.

You can also say it all in one command:

```bash
seatrials open --masters 3 --workers 2 --tools cks,helm
```

Before something risky, keep a copy and go back to it later:

```bash
seatrials open --save before-upgrade
```

```bash
seatrials open --restore before-upgrade
```

To practice troubleshooting, let the tool break something, and find out what it is:

```bash
seatrials break
```

A task does not delete your open lab. [The guide](docs/guide.md#open-labs) has the details.

## More

- [The guide](docs/guide.md): how the mock exam works, `kubectl` from your computer, disk space and settings
- `seatrials status`: your task, the time and the machines that run
- `seatrials leave`: leave the task or the mock exam, and delete its machines
- `seatrials --help`: every command, in groups
- [CONTRIBUTING.md](CONTRIBUTING.md): add a task. It needs no Go code

## License

[MIT](LICENSE)

This is an independent community project. It is not affiliated with The Linux Foundation or the CNCF, and nothing here comes from the real exam. Kubernetes and the names of the exams are trademarks of The Linux Foundation.
