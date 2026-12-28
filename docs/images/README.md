# Interface previews

The PNGs and `ui-tour.gif` show deterministic illustrative state rendered by
the real Go TUI models. They do not document an actual cluster or an exam run.
The legacy `tour.gif` is a separate recording of the older tutorial UI; the
README now uses the explicitly labelled interface tour instead.

## Regenerate the review page

From the repository root, choose a temporary output location:

```sh
SEATRIALS_DOCS_PREVIEW=/path/to/ui-preview.json go test ./internal/tui -run TestExportDocsPreview -count=1
python3 docs/images/preview.py /path/to/ui-preview.json docs/images/ui-review.html
```

Open `ui-review.html` in a browser. It contains home, task picker, task,
checks, confirmation, open lab, mock exam, results, progress and theme picker
for every theme. The HTML is self-contained and approximates terminal
rendering using Menlo/Consolas; review a real terminal before releasing.

The exporter uses embedded tasks and temporary fixture state only. It does
not read `~/.seatrials`, run Lima, create VMs or execute task scripts.

For a single screenshot, capture only the element of the screen, without the
page around it, at twice its size. The IDs are such as `menu-blue`,
`task-white` and `results-black`. Keep the caption that identifies its
illustrative state. The checked-in PNGs use the blue theme.

Rebuild the illustrative animation with ImageMagick:

```sh
magick -delay 180 docs/images/menu.png -delay 180 docs/images/list.png -delay 250 docs/images/task.png -delay 200 docs/images/checks.png -delay 200 docs/images/open.png -loop 0 -layers Optimize docs/images/ui-tour.gif
```

The generated `ui-review.html` is for local review and is not checked in.
