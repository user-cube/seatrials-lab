#!/usr/bin/env python3
"""Records a video of the tool on real machines, with captions in English and Portuguese.

    videos/record.py cka/node-not-ready ~/work/seatrials/src/videos

Needs vhs, ffmpeg and seatrials. The machines are in a folder of their own, so
your lab and your results do not change. See videos/README.md.
"""
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
# What goes to the bucket, with the same folders.
UPLOAD = HERE / "upload" / "seatrials"
LANGS = ("en", "pt")
# The path must be short: the sockets of Lima have a limit of 104 characters.
HOME = os.environ.get("SEATRIALS_VIDEOS_HOME", str(Path.home() / ".seatrials-videos"))
ENV = {**os.environ, "SEATRIALS_HOME": HOME, "SEATRIALS_NO_UPDATE_CHECK": "1"}
# The last PS1 of the machines has the name of your user. This one says "user".
PROMPT = r'''grep -q SEATRIALS_VIDEO ~/.bashrc || printf '%s\n' 'PS1="${PS1//\\u/user}" # SEATRIALS_VIDEO' >> ~/.bashrc'''


# The video of a task starts and ends in the tool: the text of the task, a shell
# in the first machine, and the checks. The tape has only what is in between.
OPEN = """Type "o"
Sleep 1.2s
Type "{number}"
Sleep 300ms
Hide
Wait /user@{node}.*\\$$/
Ctrl+L
Sleep 400ms
Show
"""
INTRO = """# en: This is the task. The O key opens a shell in a machine.
# pt: Esta é a tarefa. A tecla O abre uma shell numa máquina.
Hide
Type "clear; seatrials view"
Enter
Wait+Screen /IN PROGRESS/
Sleep 500ms
Show
Sleep 6s
"""
LEAVE = """Type "exit"
Enter
Wait+Screen /IN PROGRESS/
Sleep 1s
"""
OUTRO = """
# en: Back in the task, the C key checks the work: every check passes
# pt: De volta à tarefa, a tecla C verifica o trabalho: está tudo certo
""" + LEAVE + """Type "c"
Wait+Screen /SOLVED/
Sleep 5s
"""
# Takes a file from the machine to the next one, out of the video.
COPY = """Hide
Type "q"
Wait />$/
Type@1ms `J=$(seatrials ssh {other} -- cat {file} | tr -d '\\r'); seatrials ssh {node} -- sh -c "echo '$J' > {file}"; clear; seatrials view`
Enter
Sleep 1s
Wait+Screen /IN PROGRESS/
Sleep 300ms
Show
"""
NODES = ("lab-cp", "lab-w1")


def shell(node):
    return OPEN.format(number=NODES.index(node) + 1, node=node)


def in_the_tool(text):
    """Puts the start and the end of the tool around the commands of a task.

    "# node: lab-w1" goes to that machine, and "# node: lab-w1 join.txt" takes a file there.
    """
    def move(m):
        node, file = m[1], m[2]
        copy = COPY.format(node=node, other=NODES[1 - NODES.index(node)], file=file) if file else ""
        return LEAVE + copy + shell(node)

    return INTRO + shell(NODES[0]) + re.sub(r"^# node: (\S+)(?: (\S+))?\n", move, text, flags=re.M) + OUTRO


def seatrials(*args, check=True):
    return subprocess.run(["seatrials", *args], env=ENV, stdin=subprocess.DEVNULL, check=check,
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)


def neutral_prompt():
    """Waits for both machines, and takes the name of the user out of the prompt."""
    for node in ("lab-cp", "lab-w1"):
        while seatrials("ssh", node, "--", "sh", "-c", PROMPT, check=False).returncode:
            time.sleep(2)


def new_user():
    """Forgets that somebody did the tutorial, so the menu starts at it."""
    path = Path(HOME) / "state.json"
    if path.exists():
        state = json.loads(path.read_text())
        state.pop("tutorial", None)
        path.write_text(json.dumps(state))


def parse(text):
    """Splits a tape into its task, its commands and its captions: {command number: {lang: text}}."""
    task, commands, captions = None, [], {}
    for line in text.splitlines():
        if m := re.match(r"# task: (\S+)", line):
            task = m[1]
        elif m := re.match(r"# (en|pt): (.+)", line):
            captions.setdefault(len(commands), {})[m[1]] = m[2]
        elif line.strip() and not line.startswith("#"):
            commands.append(line)
    for at, texts in captions.items():
        if set(texts) != set(LANGS):
            sys.exit(f"the caption before command {at + 1} ({commands[at]}) must have {' and '.join(LANGS)}")
    return task, commands, captions


def run(tape, commands):
    """Runs vhs, and returns the moment of the video at which each command starts, before the correction."""
    vhs = subprocess.Popen(["vhs", str(tape)], cwd=tape.parent, env=ENV, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    starts, visible, shown, last = [], True, 0.0, time.monotonic()
    for line in vhs.stdout:
        now, line = time.monotonic(), re.sub(r"\x1b\[[0-9;]*m", "", line).strip()
        if len(starts) == len(commands):
            if line.startswith("Creating"):
                shown += now - last if visible else 0
                visible = False
            continue
        word = re.match(r"\w+", commands[len(starts)])[0]
        if not line.startswith(word):
            continue
        shown += now - last if visible and starts else 0
        last = now
        starts.append(shown)
        visible = {"Hide": False, "Show": True}.get(word, visible)
    if vhs.wait() or len(starts) != len(commands):
        sys.exit(f"vhs stopped at command {len(starts)} of {len(commands)}: {commands[len(starts) - 1]}")
    return starts, shown


def clock(seconds):
    return f"{int(seconds // 3600):02}:{int(seconds // 60 % 60):02}:{seconds % 60:06.3f}"


def main():
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    name, out = sys.argv[1], Path(sys.argv[2]).expanduser().resolve()
    text = (HERE / f"{name}.tape").read_text()
    task, commands, captions = parse(in_the_tool(text) if re.search(r"^# task: ", text, re.M) else text)
    # "cka/node-not-ready" goes to the folder "cka" of the output too.
    full, versions = name, out / "versions.json"
    out, name = (out / name).parent, Path(name).name
    upload = (UPLOAD / full).parent
    for folder in (out, upload):
        folder.mkdir(parents=True, exist_ok=True)

    print("Preparing the machines (about 3 minutes, or 6 the first time)")
    seatrials("leave", "--yes", check=False)
    seatrials("reset", "--progress", "--yes", check=False)
    new_user()
    if task:
        seatrials("start", task, "--yes")
        neutral_prompt()
    else:
        # The video itself creates the machines.
        threading.Thread(target=neutral_prompt, daemon=True).start()

    with tempfile.TemporaryDirectory() as folder:
        tape, raw = Path(folder) / f"{name}.tape", Path(folder) / "raw.mp4"
        tape.write_text("Output raw.mp4\n" + (HERE / "settings.tape").read_text() + "\n".join(commands) + "\n")
        print("Recording")
        starts, shown = run(tape, commands)
        # vhs does not know if a command failed, but the checks of the task do.
        result = seatrials("check", check=False)
        if result.returncode:
            sys.exit(f"The video does not solve the task, so it is not saved:\n{result.stdout}")
        length = float(subprocess.check_output(["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", raw]))
        print(f"The clock says {shown:.1f} seconds, and the video has {length:.1f}")
        starts = [s * length / shown for s in starts]
        ffmpeg, final = ["ffmpeg", "-v", "error", "-y"], Path(folder) / "final.mp4"
        subprocess.run([*ffmpeg, "-i", raw, "-an", "-c:v", "libx264", "-preset", "slow", "-crf", "24", "-pix_fmt", "yuv420p",
                        "-movflags", "+faststart", "-map_metadata", "-1", final], check=True)
        subprocess.run([*ffmpeg, "-ss", str(max(0, length - 1)), "-i", raw, "-frames:v", "1", "-q:v", "4", out / f"{name}.jpg"], check=True)

        # A new recording gets a new name, so browsers and Cloudflare never show an old one.
        version = hashlib.sha256(final.read_bytes()).hexdigest()[:8]
        for old in upload.glob(f"{name}.*.mp4"):
            old.unlink()
        video = Path(shutil.move(final, upload / f"{name}.{version}.mp4"))

    known = json.loads(versions.read_text()) if versions.exists() else {}
    versions.write_text(json.dumps(dict(sorted({**known, full: version}.items())), indent=2) + "\n")
    at = sorted(captions)
    for lang in LANGS:
        cues = [f"{clock(starts[a])} --> {clock(starts[b] if b is not None else length)}\n{captions[a][lang]}"
                for a, b in zip(at, [*at[1:], None])]
        (out / f"{name}.{lang}.vtt").write_text("WEBVTT\n\n" + "\n\n".join(cues) + "\n")
    seatrials("leave", "--yes", check=False)
    print(f"Done. Upload this video to the bucket: {video}")


if __name__ == "__main__":
    main()
