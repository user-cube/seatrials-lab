# Videos

Each `.tape` file here is a video for the [Sea Trials](https://seatrials.ruicoelho.dev) site. A program types the commands on real machines and records the terminal, so nobody records or edits by hand. When the screens of the tool change, record again.

| Tape | What it shows | Where |
|---|---|---|
| `tour` | The tutorial, from the menu to the end | "How to start" on the tasks page |
| `<exam>/<task>` | The solution of that task, step by step | The solution of the task on the site |

## Record a video

You need `brew install vhs ffmpeg`, the `seatrials` tool, 4 GB of free memory and 12 GB of disk. It takes about 6 minutes, and about 10 the first time.

```bash
videos/record.py cka/node-not-ready ~/work/seatrials/src/videos
```

It writes the picture and the captions in English and Portuguese to the site, and the video to `videos/upload/`, which is not in Git. Upload the folder `videos/upload/seatrials` to the root of the bucket before you merge the change of the site. A new recording gets a new name, so nobody sees an old one, and the old file can stay. To upload from the terminal, log in once with `npx wrangler login`, and then:

```bash
cd videos/upload && for f in $(find seatrials -name '*.mp4'); do npx wrangler r2 object put "<bucket>/$f" --file "$f" --content-type video/mp4 --cache-control "public, max-age=31536000, immutable" --remote; done
```

The login stays in the settings of your user, outside this folder. The machines are in `~/.seatrials-videos`, so your own lab and results do not change. To use another folder, set `SEATRIALS_VIDEOS_HOME`.

After the recording, the program runs the checks of the task. If one fails, it does not save the video. Still watch it before you publish it.

## Write a tape

Put the file in the folder of its exam, as in `tasks/`, and name it after the task. A task that is in more than one exam has only one video. Follow its `solution.md`, and start it with `# task: <name>`: the program prepares the task before it records. It also adds the start and the end of the video in the tool: the text of the task, a shell in `lab-cp`, and the checks at the end. The tape has only the commands in between.

To go to another machine, write `# node: lab-w1`: the video leaves the shell and opens the other one from the task. `# node: lab-w1 join.txt` also takes that file there, out of the video.

The commands are the ones of [VHS](https://github.com/charmbracelet/vhs#vhs-command-reference). The size and the colours are in `settings.tape`.

A caption is two comments before the command where it starts. It stays until the next one:

```
# en: The file is called ca.crt
# pt: O ficheiro chama-se ca.crt
Sleep 4s
```

- Use `Wait+Screen /text/` after a command that takes time, and not a long `Sleep`.
- `Wait+Screen` does not find a text that continues on the next line. After a long line, use `Wait /\$$/`, which waits for the prompt.
- `Hide` and `Show` cut a wait. Say so in the caption if the wait is long.
- Keep a video under 90 seconds, and give people about 4 seconds to read a result.
