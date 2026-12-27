# Videos

Each `.tape` file here is a video for the [Sea Trials](https://seatrials.ruicoelho.dev) site. A program types the commands on real machines and records the terminal, so nobody records or edits by hand. When the screens of the tool change, record again.

| Tape | What it shows | Where |
|---|---|---|
| `tour` | A task from start to end, with the menu of the tool | "How to start" on the tasks page, and the README |
| `<task>` | The solution of that task, step by step | The solution of the task on the site |

## Record a video

You need `brew install vhs ffmpeg`, the `seatrials` tool, 4 GB of free memory and 12 GB of disk. It takes about 6 minutes, and about 10 the first time.

```bash
videos/record.py node-not-ready ~/work/seatrials/src/videos
```

It writes the video, its first picture, and the captions in English and Portuguese. The machines are in `~/.seatrials-videos`, so your own lab and results do not change. To use another folder, set `SEATRIALS_VIDEOS_HOME`.

After the recording, the program runs the checks of the task. If one fails, it does not save the video. Still watch it before you publish it.

The GIF of the README comes from the same video:

```bash
ffmpeg -y -i ~/work/seatrials/src/videos/tour.mp4 -vf "fps=8,scale=800:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=32[p];[b][p]paletteuse=dither=none" docs/images/tour.gif
```

## Write a tape

Name the file after the task, follow its `solution.md`, and start it with `# task: <name>`: the program prepares the task before it records. The commands are the ones of [VHS](https://github.com/charmbracelet/vhs#vhs-command-reference). The size and the colours are in `settings.tape`.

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
