# Contributing

Problems and ideas are welcome in the [issues](https://github.com/user-cube/seatrials-lab/issues/new/choose). For a new task, open an idea first, so nobody writes the same one twice.

**Never add content from the real exam or from a paid course.** Choose topics from the public [curriculum](https://github.com/cncf/curriculum) of the exam.

## Run the code

You need [Lima](https://lima-vm.io/docs/installation/) and [Go](https://go.dev/doc/install) 1.27 or later. [`bin/seatrials`](bin/seatrials) builds the tool when the code changes, and then runs it:

```bash
bin/seatrials list
```

If you use [direnv](https://direnv.net/), add `PATH_add bin` to its file in this folder, and the `seatrials` command works as soon as you enter.

Set `SEATRIALS_HOME` to another folder to keep your own lab apart. Only one lab can run at a time.

## Test

```bash
go test ./...
```

## Add a task

A task is a folder in `tasks/<exam>/`, such as [`tasks/cka/`](tasks/cka), and it needs no Go code. Its name is unique across the exams.

| File | Content |
|---|---|
| `task.yaml` | The text, the domain, the topics, the time, the steps and the checks |
| `solution.md` | The explanation |
| `*.sh` | The scripts for the setup and the solution. They run as root in the VMs |

`topics` are the ids of the topics of the notes of the exam on the website, such as `[node-problems]`: for the CKA, the files in [`content/cka/notes/`](https://github.com/user-cube/seatrials/tree/main/content/cka/notes) of its repository. The website links each task to the notes of its topics, and the topics to the task. Its checks refuse an id it does not know.

A task that also fits another exam stays in one folder, and `also` in its `task.yaml` says where it belongs there. It has one result for both. Use it only when the whole task is in the curriculum of the other exam:

```yaml
also:
  ckad:
    domain: Services and Networking
    topics: [ingress-rules]
```

The statement starts with the node to work on, as in the exam. The solution says on which node each command runs, and has every command: a reader must be able to follow it word by word.

Two rules:

1. A check looks at the result, not at the commands. Any correct way to solve the task must pass.
2. Every check fails after the setup, and passes after the solution. Test this on real VMs:

   ```bash
   go run ./cmd/seatrials verify <task>
   ```

## Add an exam

An exam is a folder in [`tasks/`](tasks) with an `exam.yaml` and its tasks. It can also use tasks of other exams, with `also`. The folder has the id of the exam on the website, such as `ckad`:

```yaml
name: CKAD
title: Certified Kubernetes Application Developer
pass: 66 # the percentage that passes the exam
experimental: true # until somebody reviews its tasks
domains: # from the public curriculum, with the weights
  Application Design and Build: 20
  # ...
docs: # what the browser of the real exam can open. An exam without a browser has "offline: true" instead
  - name: Kubernetes
    url: https://kubernetes.io/docs/
  # ...
```

Every exam uses the same two nodes and the same cluster. The folder also gives the exam its own command, such as `seatrials ckad`, so its name can not be the one of another command. With more than one exam, `seatrials list` groups the tasks by exam.

## Update the website

The [Sea Trials](https://seatrials.ruicoelho.dev) website shows the same tasks, from `content/<exam>/lab.json` in its repository. After each release, the `site` job in `.github/workflows/test.yml` exports the tasks there. When a file differs or is missing, it opens a pull request in [user-cube/seatrials](https://github.com/user-cube/seatrials), or updates the one still open, on the branch `lab-tasks`.

To see the website with tasks that are not released yet, export them to a local copy of it:

```bash
go run ./cmd/seatrials export cka > ../seatrials/content/cka/lab.json
```

## Titles and releases

The title of a pull request becomes the commit on `main`, and decides the next version:

| Title | Version |
|---|---|
| `fix: ...` | 1.0.0 to 1.0.1 |
| `feat: ...` | 1.0.0 to 1.1.0 |
| `feat!: ...` | 1.0.0 to 2.0.0 |
| `docs:`, `test:`, `ci:`, `chore:` | no release |

Each release builds the binaries and updates the formula in [homebrew-tap](https://github.com/user-cube/homebrew-tap).
