# Sea Trials Lab

Hands-on practice for the Certified Kubernetes Administrator (CKA) exam. `seatrials` prepares a problem on a real cluster, in virtual machines on your computer, and checks your result.

This is a prototype with two tasks. It is not an official product of the CNCF or the Linux Foundation, and nothing here comes from the real exam.

## What you need

- macOS or Linux (tested only on a Mac with Apple silicon)
- [Lima](https://lima-vm.io/docs/installation/) 2.0 or later
- [Go](https://go.dev/doc/install) 1.27 or later, to build the tool
- 4 GB of free memory and about 10 GB of disk
- `kubectl`, only if you want to use it from your computer

## Install

```bash
go install ./cmd/seatrials
```

To work on the code, use [`bin/seatrials`](bin/seatrials) instead. It builds the tool when the code changes, and then runs it. If you use [direnv](https://direnv.net/), add `PATH_add bin` to its file in this folder, and the `seatrials` command works as soon as you enter.

## Do a task

1. Open two terminals side by side.
2. In the first one, start a task. It stays open with the text and the clock.

   ```bash
   seatrials start node-not-ready
   ```

3. In the second one, point `kubectl` to the lab, and solve the task.

   ```bash
   eval "$(seatrials env)"
   ```

4. Check the result: press `c` in the first terminal, or run this in the second one. The score shows in both.

   ```bash
   seatrials check
   ```

After the first check, press `s` to read the solution.

The first start creates the VMs and the cluster, so it takes about 5 minutes. After that, a task is ready in about 2 minutes. A bar shows the progress, and it learns the times of your computer.

## Commands

| Command | What it does |
|---|---|
| `list` | List the tasks, with your best result for each |
| `start <task>` | Prepare a task on a clean lab and show it (`--no-tui` prints it and exits) |
| `view` | Show the current task again |
| `check` | Check the task and show the score |
| `solution [task]` | Explain how to solve a task |
| `ssh <node>` | Open a shell in `cka-cp` or `cka-w1` |
| `env` | Print the setting that points `kubectl` to the lab |
| `up` | Start the lab with a working cluster (`--empty` for two clean VMs) |
| `down` | Stop the VMs and keep the work |
| `reset` | Replace the lab with a clean one |
| `delete` | Delete every VM of this tool. Your best results stay |

Everything is in `~/.seatrials`, including the VMs. Your other Lima VMs and your own kubeconfig are not touched. Set `SEATRIALS_HOME` to use another folder.

## Add a task

A task is a folder in [`tasks/`](tasks), and it needs no Go code:

| File | Content |
|---|---|
| `task.yaml` | The text, the domain, the time, the steps and the checks |
| `solution.md` | The explanation |
| `*.sh` | The scripts for the setup and the solution. They run as root in the VMs |

Two rules:

1. A check looks at the result, not at the commands. Any correct way to solve the task must pass.
2. Every check fails after the setup, and passes after the solution. Test this on real VMs:

   ```bash
   go run ./cmd/seatrials verify <task>
   ```

## Test

```bash
go test ./...
```

## License

[MIT](LICENSE)
