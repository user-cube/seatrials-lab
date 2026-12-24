# Sea Trials Lab

[![Test](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/user-cube/seatrials-lab/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/user-cube/seatrials-lab)](https://github.com/user-cube/seatrials-lab/releases)
[![License: MIT](https://img.shields.io/github/license/user-cube/seatrials-lab)](LICENSE)

Hands-on practice for the CKA, CKAD, CKS and CKNE exams. `seatrials` prepares a problem on a real Kubernetes cluster, in virtual machines on your computer, and checks your result.

![A task on the left, and a terminal with kubectl on the right](docs/images/task.png)

It is part of [Sea Trials](https://seatrials.ruicoelho.dev), where you can read every task for the [CKA](https://seatrials.ruicoelho.dev/cka-tasks), the [CKAD](https://seatrials.ruicoelho.dev/ckad-tasks), the [CKS](https://seatrials.ruicoelho.dev/cks-tasks) and the [CKNE](https://seatrials.ruicoelho.dev/ckne-tasks).

## Install

```bash
brew install user-cube/tap/seatrials
```

You need macOS or Linux, 4 GB of free memory and about 12 GB of disk. It is tested only on a Mac with Apple silicon. Without Homebrew, see [the guide](docs/guide.md#install-without-homebrew).

## Do a task

1. Choose a task, and press Enter to start it. The first time takes about 5 minutes, and then about 2.

   ```bash
   seatrials cka
   ```

2. In a second terminal, open a shell on the node and solve the task there.

   ```bash
   seatrials ssh lab-cp
   ```

3. Press `c` in the first terminal to check your work, and `s` to read the solution.

The other exams work the same way: `seatrials ckad`, `seatrials cks` and `seatrials ckne`.

## Take a mock exam

Ten tasks, one clock, and no help until the end:

```bash
seatrials cka --exam
```

## More

- [The guide](docs/guide.md): how the mock exam works, `kubectl` from your computer, disk space and settings
- `seatrials --help`: every command
- [CONTRIBUTING.md](CONTRIBUTING.md): add a task. It needs no Go code

## License

[MIT](LICENSE)

This is an independent community project. It is not affiliated with The Linux Foundation or the CNCF, and nothing here comes from the real exam. Kubernetes and the names of the exams are trademarks of The Linux Foundation.
