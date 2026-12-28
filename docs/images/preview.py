#!/usr/bin/env python3
"""Render exported TUI screens as a self-contained visual-review page.

Usage: python3 docs/images/preview.py /path/to/ui-preview.json /path/to/preview.html
No external dependencies. The JSON comes from TestExportDocsPreview.
"""
import html
import json
import re
import sys
from pathlib import Path

ANSI = ['#18263b', '#ff7d8a', '#4fd1ae', '#ffd166', '#78b5ff', '#c3a1ff', '#8fd3ff', '#f4f9ff']


def indexed(n):
    if n < 16:
        return ANSI[n % 8]
    if n >= 232:
        v = 8 + (n - 232) * 10
        return f'#{v:02x}{v:02x}{v:02x}'
    n -= 16
    levels = [0, 95, 135, 175, 215, 255]
    return '#' + ''.join(f'{levels[v]:02x}' for v in (n // 36, n // 6 % 6, n % 6))


def mix(front, back):
    a, b = (([int(c[i:i + 2], 16) for i in (1, 3, 5)]) for c in (front, back))
    return '#' + ''.join(f'{round(x * .6 + y * .4):02x}' for x, y in zip(a, b))


def ansi_html(raw, page_fg, page_bg):
    fg = bg = None
    bold = faint = reverse = False
    out = []
    last = 0

    def emit(text):
        front, back = fg, bg
        if reverse:
            front, back = bg or '#0c1a30', fg or '#f4f9ff'
        # Faint text goes halfway to the background, as in most terminals.
        if faint:
            front = mix(front or page_fg, back or page_bg)
        css = ''
        if front:
            css += f'color:{front};'
        if back:
            css += f'background:{back};'
        if bold:
            css += 'font-weight:700;'
        out.append(f'<span style="{css}">{html.escape(text)}</span>')

    for match in re.finditer(r'\x1b\[([0-9;]*)m', raw):
        emit(raw[last:match.start()])
        last = match.end()
        codes = [int(p or 0) for p in match[1].split(';')]
        i = 0
        while i < len(codes):
            n = codes[i]
            if n == 0:
                fg = bg = None
                bold = faint = reverse = False
            elif n == 1:
                bold = True
            elif n == 2:
                faint = True
            elif n == 7:
                reverse = True
            elif n == 22:
                bold = faint = False
            elif n == 27:
                reverse = False
            elif n == 39:
                fg = None
            elif n == 49:
                bg = None
            elif 30 <= n <= 37 or 90 <= n <= 97:
                fg = ANSI[n % 10]
            elif 40 <= n <= 47 or 100 <= n <= 107:
                bg = ANSI[n % 10]
            elif n in (38, 48) and i + 2 < len(codes):
                if codes[i + 1] == 2 and i + 4 < len(codes):
                    colour = '#' + ''.join(f'{v:02x}' for v in codes[i + 2:i + 5])
                    i += 4
                elif codes[i + 1] == 5:
                    colour = indexed(codes[i + 2])
                    i += 2
                else:
                    i += 1
                    continue
                if n == 38:
                    fg = colour
                else:
                    bg = colour
            i += 1
    emit(raw[last:])
    return ''.join(out)


def main():
    screens = json.loads(Path(sys.argv[1]).read_text())
    cards = []
    for screen in screens:
        theme = screen['Theme']
        # The terminal theme has no colours of its own, so it shows on the blue.
        bg, fg = screen['Background'] or '#0c1a30', screen['Text'] or '#f4f9ff'
        cards.append(f'<article id="{screen["ID"]}" style="background:{bg};color:{fg}">'
                     f'<header>Sea Trials · {html.escape(screen["Title"])} · {theme} · illustrative state</header>'
                     f'<pre>{ansi_html(screen["Content"], fg, bg)}</pre></article>')
    page = '''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Sea Trials · UI review</title><style>
*{box-sizing:border-box}body{margin:0;padding:24px;background:#dce5ef;color:#0b2345;font:15px system-ui}
h1{margin:0 0 8px}p{margin:0 0 24px;max-width:85ch}article{width:max-content;border-radius:10px;overflow:hidden;margin:0 0 24px;box-shadow:0 5px 24px #0b234522}
header{height:34px;padding:9px 16px;font:12px system-ui;border-bottom:1px solid #7895a433;opacity:.8}
pre{font:13px/20px Menlo,Consolas,monospace;margin:0;padding:14px 12px;white-space:pre;font-variant-ligatures:none}
</style><h1>Sea Trials / UI review</h1><p>Rendered from the actual Go TUI with deterministic, illustrative data. No VMs, shell sessions or exam results were produced. Browser font rendering approximates terminal rendering.</p>'''
    Path(sys.argv[2]).write_text(page + ''.join(cards) + '</html>')


if __name__ == '__main__':
    main()
