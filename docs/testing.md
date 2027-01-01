# Tests and measurements

[← README](../README.md)

## Tests

- `go test ./...`: package `preview` (the page contains the Markdown output and the diagram; a diagram error does
  not stop the preview; raw HTML does not reach the page; code blocks are highlighted and a block in an unknown
  language stays safe plain text; the kind of page follows the extension, and the extensions declared in `App-Info.plist`
  match the list in the code; windows-1250, ISO-8859-2 and UTF-16 text is decoded;
  front matter is shown escaped as metadata, shortcodes become emoji outside code, local pictures are embedded
  while other files, missing files, files over the limit and web addresses keep their address; `preview.Version` equals `CFBundleShortVersionString` in both `Info.plist`
  files).
- `go test ./tools/bench`: the input of the comparison is byte for byte the one listed in
  `testdata/SHA256SUMS`, and every file in `testdata/bench` and `testdata/features` is listed.
- `go test -tags nohighlight ./...`: the same without highlighting (the test checks that a code block is plain
  text).
- Formulas (default build): `$…$`, `$$…$$` and a `math` block become MathML, `$5 and $6` stays text, a formula
  outside the subset of gomathgo is replaced by its message and escaped source without stopping the page, and a
  code block function for `math` cannot take math blocks. `go test -tags nomath ./...` checks that without
  formulas a dollar is text and a `math` block is code; the four combinations with `nohighlight` all pass.
- The macOS part is checked by hand: `macos/build.sh install`, then `qlmanage -p file.md` or Space in Finder. The
  footer of the page ("GoPeekGo 0.3.0 · gomdgo + gomermaidgo + gohighlightgo + gomathgo · size · time") shows that the
  preview comes from this extension, and from which variant.

## Comparison measurements: gopeekgo and QLMarkdown

The measurement can be repeated: `go run ./tools/bench` (time, memory, size) and `go run ./tools/features` (the
feature rows) in the root of the repository, on the files in `testdata/bench/` and `testdata/features/`. The
input (with checksums), the method and the limits are described in [`benchmark.md`](benchmark.md). Every number
of the comparison in `README.md` must come from a row of this section; measurements made in another way are not
published. The advantage is `(QLMarkdown − gopeekgo) / QLMarkdown × 100%`.

### 2027-01-01, version 0.3.0: front matter, emoji shortcodes and local images with gomdgo v0.3.0

The working tree on `c4650f6` with the changes of ADR 0009 (gomdgo v0.3.0; gomermaidgo v0.3.1, gohighlightgo
v0.2.0 and gomathgo v0.1.0 as in `c4650f6`; before the version number was changed to 0.3.0). Same tool, input and flags as below.
Environment: Apple M4, macOS 27.0.1, mains power, Go 1.27.5, QLMarkdown 1.5.7, 15 runs per cell, other
programs open on the machine. This section is the source of the README table.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 4.7 ms (4.2 ms) | 22.6 ms (21.8 ms) | 79% | 9.4 MB | 21.8 MB | 57% |
| `diagram.md` | 202 B | 4.4 ms (4.0 ms) | 18.2 ms (17.3 ms) | 76% | 10.1 MB | 18.4 MB | 45% |
| 55 × `document.md` | 1,347,445 B | 19.0 ms (17.8 ms) | 214.6 ms (212.9 ms) | 91% | 34.3 MB | 59.7 MB | 43% |
| `code.md` | 15,429 B | 4.6 ms (4.0 ms) | 49.4 ms (48.9 ms) | 91% | 10.1 MB | 21.2 MB | 52% |
| 87 × `code.md` | 1,342,323 B | 32.7 ms (31.7 ms) | 2,226.1 ms (2,210.6 ms) | 99% | 44.7 MB | 57.3 MB | 22% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 8,462,355 B | 63,896,352 B | 87% |
| extension bundle `.appex` | 8,373,168 B | 11,453,601 B | 27% |
| extension executable, arm64 slice | 8,366,992 B | 5,426,192 B | −54% |

The executable is 289,664 B larger than on 2026-12-31, mostly the emoji table (1913 names) and gomdgo v0.3.0.
The feature probe (`go run ./tools/features`, the same day) now gives for gopeekgo the same as for QLMarkdown in
the three rows of ADR 0009: front matter "shown as metadata", emoji shortcodes "yes", image with a relative
path "embedded in the page"; the other rows are as before. In the installed extension (checked by eye in
Quick Look, not part of the comparison) the front matter block, the emoji and images from the same folder and
a subfolder show; macOS first asks whether GoPeekGo may open files in the Documents folder, and the page waits
for the answer.

### 2026-12-31, version 0.2.2, formulas: gomdgo v0.2.2 and gomathgo v0.1.0

The working tree of version 0.2.2 on `68b7d2d` (before the version number was changed; gomermaidgo v0.3.1 and
gohighlightgo v0.2.0 as in `68b7d2d`). Same tool, input and flags as in the runs below; the probe file
`testdata/features/math-block.md` is new. Environment: Apple M4, macOS 27.0.1, mains power, **Go 1.27.5**,
QLMarkdown 1.5.7, 15 runs per cell, other programs open on the machine, among them a Parallels virtual machine.
It was the source of the README table until 2027-01-01.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 4.8 ms (4.5 ms) | 25.5 ms (24.3 ms) | 81% | 9.2 MB | 21.8 MB | 58% |
| `diagram.md` | 202 B | 4.7 ms (4.5 ms) | 21.8 ms (19.4 ms) | 79% | 9.8 MB | 18.3 MB | 46% |
| 55 × `document.md` | 1,347,445 B | 18.8 ms (18.0 ms) | 221.2 ms (216.3 ms) | 91% | 33.7 MB | 59.6 MB | 43% |
| `code.md` | 15,429 B | 4.9 ms (4.6 ms) | 51.6 ms (50.5 ms) | 90% | 9.8 MB | 21.2 MB | 54% |
| 87 × `code.md` | 1,342,323 B | 33.0 ms (32.3 ms) | 2,229.2 ms (2,208.8 ms) | 99% | 43.9 MB | 57.2 MB | 23% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 8,171,432 B | 63,896,352 B | 87% |
| extension bundle `.appex` | 8,083,504 B | 11,453,601 B | 29% |
| extension executable, arm64 slice | 8,077,328 B | 5,426,192 B | −49% |

This is the second run; the first, minutes earlier, gave 4.9, 5.7, 19.0, 5.2 and 32.8 ms and the same sizes.
All times are about 1 ms higher than on 2026-12-14, and so are those of version 0.2.1 measured the same day
from a clean copy of `68b7d2d`: 5.0, 4.7, 17.8, 4.9 and 32.6 ms, 8.6, 9.4, 33.2, 9.4 and 43.5 MB, application
7,974,360 B. The change comes from the environment (Go 1.27.5 instead of 1.26.6, which also makes the
application 0.3 MB smaller, and the virtual machine), not from gopeekgo. Against that copy, 300 runs of each
converter, alternating, done twice, gave 0.14–0.21 ms more for version 0.2.2 on an empty file, `diagram.md`
and `document.md` alike: the cost is in starting the program (`GODEBUG=inittrace=1` shows 0.1 ms for the
tables of `gomathgo/formula`), not in the conversion, and a Quick Look extension process pays it once. The
check was a one-off script and is not part of the comparison.

With `-tags nomath`: 5.7, 4.6, 19.9, 5.1 and 33.2 ms; 8.7, 9.4, 33.3, 9.4 and 43.4 MB; application 8,008,520 B,
executable 7,914,416 B, so formulas add 162,912 B and about 0.4 MB of memory. The five inputs have no formulas;
the pages of all 32 Markdown files of the repository are the same as with version 0.2.1 apart from the
stylesheet, except the probe `math.md`, whose formulas are now MathML.

The feature probe gives the same results as before, and for the two math rows: `math.md` "yes, MathML in the
page" against "yes, a script in the preview", `math-block.md` "yes, MathML in the page" against "no, shown as
code". A sample page with inline, displayed, fenced, matrix and table formulas and two errors, rendered to PDF
by `WKWebView` in the light and the dark appearance, shows every formula drawn; this check was done by eye and
is not part of the comparison.

### 2026-12-14, version 0.2.1, gomermaidgo v0.3.0 and gohighlightgo v0.2.0

The working tree of version 0.2.1 on `6b15132`: only the two libraries changed. Same tool, input and flags as in the runs
below. Environment: Apple M4, macOS 27.0.1, mains power, Go 1.26.6, gomdgo v0.1.1, QLMarkdown 1.5.7, 15 runs per cell,
other programs open on the machine (load average 2.4–2.9). This section was the source of the README table until version 0.2.2.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.6 ms (3.3 ms) | 22.1 ms (21.4 ms) | 84% | 8.7 MB | 21.8 MB | 60% |
| `diagram.md` | 202 B | 3.4 ms (3.3 ms) | 17.5 ms (16.7 ms) | 81% | 9.4 MB | 18.3 MB | 49% |
| 55 × `document.md` | 1,347,445 B | 16.3 ms (15.8 ms) | 219.1 ms (213.8 ms) | 93% | 33.6 MB | 59.7 MB | 44% |
| `code.md` | 15,429 B | 3.8 ms (3.6 ms) | 49.5 ms (49.0 ms) | 92% | 9.5 MB | 21.3 MB | 55% |
| 87 × `code.md` | 1,342,323 B | 31.7 ms (30.9 ms) | 2,210.6 ms (2,195.9 ms) | 99% | 43.8 MB | 57.2 MB | 24% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 8,274,920 B | 63,896,352 B | 87% |
| extension bundle `.appex` | 8,186,992 B | 11,453,601 B | 29% |
| extension executable, arm64 slice | 8,180,816 B | 5,426,192 B | −51% |

This is the second run. The first, minutes earlier, gave 3.7, 4.0, 16.4, 3.6 and 30.9 ms; its 4.0 ms for `diagram.md`
(77% less than QLMarkdown) led to a check against version 0.2.0: 300 runs of each program, alternating, done twice, gave
3.70 and 3.80 ms for 0.2.0 and 3.71 and 3.81 ms for 0.2.1, so the speed did not change. The check was a one-off script
and is not part of the comparison. For the three small inputs both versions write the same page, apart from the footer.

With `-tags nohighlight`: 2.8, 2.7, 14.9, 2.4 and 10.7 ms; 7.0, 7.7, 31.3, 6.7 and 19.0 MB; application 7,792,456 B,
executable 7,698,352 B, so highlighting adds 482,464 B. The feature probe gives the same results as before.

### 2026-12-13, version 0.2.0, mains power

Commit `6076523` (the release 0.2.0), same tool, input and flags as in the runs below, repeated because the first run of
the day was on battery power. Environment: Apple M4, macOS 27.0.1, **mains power**, Go 1.26.6, gomdgo v0.1.1,
gomermaidgo v0.2.0, gohighlightgo v0.1.2, QLMarkdown 1.5.7, 15 runs per cell, other programs open on the machine
(load average 1.9 at the start). This section was the source of the README table of version 0.2.0 on `main`.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.5 ms (3.3 ms) | 21.8 ms (21.5 ms) | 84% | 8.7 MB | 21.8 MB | 60% |
| `diagram.md` | 202 B | 3.4 ms (3.2 ms) | 17.6 ms (16.4 ms) | 81% | 9.4 MB | 18.3 MB | 49% |
| 55 × `document.md` | 1,347,445 B | 16.5 ms (15.7 ms) | 209.7 ms (205.7 ms) | 92% | 33.4 MB | 59.6 MB | 44% |
| `code.md` | 15,429 B | 3.6 ms (3.4 ms) | 47.9 ms (47.6 ms) | 93% | 9.1 MB | 21.2 MB | 57% |
| 87 × `code.md` | 1,342,323 B | 31.1 ms (30.7 ms) | 2,226.0 ms (2,189.0 ms) | 99% | 43.7 MB | 57.2 MB | 24% |

The sizes on disk are the same as in the battery run below: application 8,255,608 B against 63,896,352 B (87%),
extension bundle 8,167,680 B against 11,453,601 B (29%), executable 8,161,504 B against 5,426,192 B (−50%).

With `-tags nohighlight`: 3.0, 3.0, 16.4, 2.8 and 11.5 ms; 7.0, 7.6, 31.4, 6.5 and 18.9 MB. Four of the five times of
QLMarkdown were 6–12% higher in this second run than in the first, so the machine was busier then.

### 2026-12-13, version 0.2.0, gomermaidgo v0.2.0

The working tree of version 0.2.0 on `85e24d4`: previews of Mermaid and source files (ADR 0006) and all 33 diagram
types of gomermaidgo v0.2.0. Same tool, input and flags as in the run below. Environment: Apple M4, macOS 27.0.1,
**battery power** (the earlier runs were on mains power; both programs ran in the same conditions), Go 1.26.6, gomdgo
v0.1.1, gohighlightgo v0.1.2, QLMarkdown 1.5.7, 15 runs per cell. This section was the source of the README table in the tag v0.2.0.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.5 ms (3.3 ms) | 22.1 ms (21.5 ms) | 84% | 8.7 MB | 21.8 MB | 60% |
| `diagram.md` | 202 B | 3.4 ms (3.3 ms) | 17.6 ms (16.7 ms) | 81% | 9.4 MB | 18.4 MB | 49% |
| 55 × `document.md` | 1,347,445 B | 16.4 ms (15.8 ms) | 214.0 ms (210.3 ms) | 92% | 33.3 MB | 59.6 MB | 44% |
| `code.md` | 15,429 B | 3.9 ms (3.7 ms) | 49.1 ms (48.2 ms) | 92% | 9.1 MB | 21.3 MB | 57% |
| 87 × `code.md` | 1,342,323 B | 30.9 ms (30.6 ms) | 2,211.7 ms (2,203.9 ms) | 99% | 43.6 MB | 57.3 MB | 24% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 8,255,608 B | 63,896,352 B | 87% |
| extension bundle `.appex` | 8,167,680 B | 11,453,601 B | 29% |
| extension executable, arm64 slice | 8,161,504 B | 5,426,192 B | −50% |

The executable grew by 987,456 B since 0.1.0. With `-tags nohighlight`: 2.8, 2.7, 14.6, 2.4 and 10.2 ms; 7.1, 7.7, 31.3,
6.8 and 18.9 MB; application 7,774,152 B, executable 7,680,048 B, so highlighting adds 481,456 B. The feature
probe (`tools/features`) gives the same results as in version 0.1.0 with the fixed flags.

### 2026-11-26, version 0.1.0, QLMarkdown 1.5.7 with fixed flags, application built by the tool

The first run in which the results do not depend on the machine's setup: QLMarkdown gets the fixed flags of
`tools/internal/rival` (its saved settings plus `--alert on`, appearance light), the size rows measure the
application `tools/bench` builds from the tree, and `testdata/SHA256SUMS` pins the input. Environment: Apple M4,
macOS 27.0.1, mains power, Go 1.26.6, gomdgo v0.1.1, gomermaidgo v0.1.0, gohighlightgo v0.1.2, 15 runs per cell.
This section was the source of the README table of version 0.1.0.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.7 ms (3.3 ms) | 21.4 ms (21.0 ms) | 82% | 8.0 MB | 21.8 MB | 63% |
| `diagram.md` | 202 B | 3.3 ms (3.3 ms) | 17.0 ms (16.3 ms) | 80% | 8.8 MB | 18.3 MB | 52% |
| 55 × `document.md` | 1,347,445 B | 15.9 ms (15.3 ms) | 212.1 ms (206.7 ms) | 93% | 32.8 MB | 59.6 MB | 45% |
| `code.md` | 15,429 B | 3.7 ms (3.4 ms) | 48.3 ms (47.5 ms) | 92% | 8.6 MB | 21.2 MB | 59% |
| 87 × `code.md` | 1,342,323 B | 30.5 ms (30.2 ms) | 2,207.3 ms (2,195.1 ms) | 99% | 42.9 MB | 57.2 MB | 25% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 7,259,274 B | 63,896,352 B | 89% |
| extension bundle `.appex` | 7,177,500 B | 11,453,601 B | 37% |
| extension executable, arm64 slice | 7,174,048 B | 5,426,192 B | −32% |

The same with `-tags nohighlight` (criterion H5): 2.7, 2.6, 14.4, 2.4 and 10.2 ms; 6.3, 7.2, 30.5, 5.9 and
18.2 MB; application 6,761,578 B, executable 6,676,352 B. Highlighting therefore adds 497,696 B to the
executable, 0.7–1.3 ms on the small inputs and 20.3 ms on 1.3 MB of code, as in the run below.

Feature probe in the same run (`tools/features`): as in the table of the feature section, except GitHub alerts,
which QLMarkdown now renders (`yes`), because the fixed flags turn them on.

### 2026-11-26, version 0.1.0 with highlighting (gohighlightgo v0.1.2), working tree on `a6ff34b`

Environment: Apple M4, macOS 27.0.1, mains power, Go 1.26.6, gomdgo v0.1.1, gomermaidgo v0.1.0, gohighlightgo
v0.1.2, QLMarkdown 1.5.7 with the settings below, 15 runs per cell. New input: `code.md` (21 code blocks in 19
languages) and 87 copies of it; it shows the cost of highlighting, which the earlier files hardly had.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.3 ms (3.2 ms) | 21.4 ms (20.8 ms) | 84% | 8.1 MB | 21.7 MB | 63% |
| `diagram.md` | 202 B | 3.3 ms (3.2 ms) | 16.7 ms (16.3 ms) | 80% | 8.8 MB | 18.2 MB | 52% |
| 55 × `document.md` | 1,347,445 B | 15.7 ms (15.2 ms) | 213.6 ms (210.5 ms) | 93% | 32.8 MB | 59.5 MB | 45% |
| `code.md` | 15,429 B | 3.5 ms (3.4 ms) | 47.9 ms (47.3 ms) | 93% | 8.7 MB | 21.1 MB | 59% |
| 87 × `code.md` | 1,342,323 B | 31.2 ms (30.6 ms) | 2,222.1 ms (2,201.0 ms) | 99% | 42.8 MB | 57.2 MB | 25% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 7,258,656 B | 63,896,352 B | 89% |
| extension bundle `.appex` | 7,177,500 B | 11,453,601 B | 37% |
| extension executable, arm64 slice | 7,174,048 B | 5,426,192 B | −32% |

QLMarkdown's settings during the measurement (`qlmarkdown_cli --show-settings`; the tools record them too):
highlighting on, Mermaid 12.0.0 and MathJax 4.1.3 loaded from `cdn.jsdelivr.net`, GitHub alerts (`--alert`)
off, emoji as glyphs, YAML header for all files, local images embedded in the page, `--tag-filter` on.

#### gohighlightgo criterion H5: the same measurement with `-tags nohighlight`

| | with highlighting | `nohighlight` | difference |
|---|--:|--:|--:|
| extension executable, arm64 | 7,174,048 B | 6,676,352 B | +497,696 B (+7.5%) |
| application, sum of file sizes | 7,258,656 B | 6,761,578 B | +497,078 B |
| `document.md` | 3.3 ms | 2.6 ms | +0.7 ms |
| `code.md` | 3.5 ms | 2.4 ms | +1.1 ms |
| 87 × `code.md` (1.3 MB of code) | 31.2 ms | 10.5 ms | +20.7 ms |
| memory, 87 × `code.md` | 42.8 MB | 18.2 MB | +24.6 MB |

On small files the cost is mostly start-up (language definitions loaded lazily, names registered in the
`CodeBlocks` map). The `nohighlight` variant against QLMarkdown: 88%, 85%, 93%, 95%, 100% less time and 71%,
61%, 49%, 72%, 68% less memory, in the same order of inputs; executable −23%.

### 2026-11-26, commit `a6ff34b` with the measuring tool (without highlighting)

Environment: Apple M4, macOS 27.0.1, mains power, Go 1.26.6, gomdgo v0.1.1, gomermaidgo v0.1.0, QLMarkdown
1.5.7, 15 runs per cell.

| input | size | gopeekgo, median (min) | QLMarkdown, median (min) | advantage | gopeekgo memory | QLMarkdown memory | advantage |
|---|--:|--:|--:|--:|--:|--:|--:|
| `document.md` | 24,499 B | 3.6 ms (2.9 ms) | 22.4 ms (21.9 ms) | 84% | 6.3 MB | 21.7 MB | 71% |
| `diagram.md` | 202 B | 2.7 ms (2.6 ms) | 17.5 ms (17.1 ms) | 85% | 7.0 MB | 18.2 MB | 62% |
| 55 × `document.md` | 1,347,445 B | 14.4 ms (14.1 ms) | 214.3 ms (211.3 ms) | 93% | 30.6 MB | 59.4 MB | 49% |

| size on disk | gopeekgo | QLMarkdown | advantage |
|---|--:|--:|--:|
| application, sum of file sizes | 6,739,672 B | 63,896,352 B | 89% |
| extension bundle `.appex` | 6,679,628 B | 11,453,601 B | 42% |
| extension executable, arm64 slice | 6,676,176 B | 5,426,192 B | −23% |

### First measurement, 2026-11-25 (replaced)

The first numbers (4.2 ms / 21.5 ms on 24 kB; 14.9 ms / 199.8 ms on 1.3 MB; application 6.6 MB / 64.0 MB) came
from an ad hoc script, from the `gomdgo-mermaid` command instead of the code of this repository, and from files
outside the repository, so they could not be repeated. They were replaced by the measurement of 2026-11-26 and are
no longer quoted anywhere.

## Feature probe: gopeekgo and QLMarkdown

`go run ./tools/features`: each feature is a separate frozen file in `testdata/features/`, and the rule by which
the tool recognises the result in the page is written in `tools/features/main.go`. The rules read the content of
the page without its `<style>` and `<script>` elements, so that a class name in a stylesheet does not pass for
content (it did in the first version of the tool: QLMarkdown's alert came out "yes" because of its CSS).

### 2026-11-26, version 0.1.0, QLMarkdown 1.5.7 with its saved settings (before the fixed flags)

| feature | file | gopeekgo | QLMarkdown |
|---|---|---|---|
| tables, task lists, strikethrough, `www.` links, footnotes, heading identifiers | `table.md` … `heading-id.md` | yes | yes |
| GitHub alerts (`> [!NOTE]`) | `alert.md` | yes | no (with these settings; `--alert on` turns them on) |
| Mermaid diagrams | `mermaid.md` | SVG in the page | Mermaid.js in the preview |
| syntax highlighting | `code.md` | yes | yes |
| math | `math.md` | no | yes, a script in the preview |
| YAML front matter | `front-matter.md` | read as Markdown | shown as metadata |
| emoji shortcodes | `emoji.md` | no | yes |
| image with a relative path | `image.md` | left as an address | embedded in the page |
| `<script>` in the source | `raw-script.md` | shown as text | shown as text |
| other raw HTML (`<b>`) | `raw-tag.md` | shown as text | rendered |
| `javascript:` link | `javascript-link.md` | removed | kept |
| scripts in the pages, where from | all | none | 4 `<script>` elements; `cdn.jsdelivr.net` |

Outside the tool, checked by hand on 2026-11-25 (`codesign`, `spctl`, `lipo`, GitHub API): the QLMarkdown bundle
is signed with a Developer ID and notarized, the extension executable is universal (x86_64 + arm64), the licence
is GPL-3.0, 3,795 stars and 124 forks. Correction to the probe of 2026-11-25: QLMarkdown does not remove
`<script>`, it shows it as text (`&lt;script>`), like gopeekgo.

A finding for gomdgo (for the next batch of notes): a YAML header (`---`, `title: front`, `---`) comes out as a
thematic break and an `<h2>` heading. That follows CommonMark, but YAML headers are common in notes and
documentation; to be decided whether the library should skip them or return them separately (an option), or the
preview page should do it.

## Fuzzing of gohighlightgo

ADR 0003 (update of 2026-11-26) released gopeekgo before the 24-hour fuzzing of gohighlightgo. The result, with the
details in the [test log of gohighlightgo](https://github.com/polestorm/gohighlightgo/blob/main/docs/test-log.md):

| commit | station, date | `FuzzHTML` | `FuzzDefinition` |
|---|---|---|---|
| `8b29301` | Synology (linux/amd64), 2026-11-26 – 27 | 20 h wall-clock, ok, without coverage guidance | failure after 6 s: panic `word RETURN in two classes` |
| `eb1d318` | M6 (darwin/arm64), 2026-12-03 – 04 | 24 core hours, ok | failure after 111 s: the same panic for `COALESCE` |
| `2f5d777`, with the fix | M5 Pro (darwin/arm64), 2026-12-04 | 24 core hours (4 h × 6), 64,192,276 execs, ok | 24 core hours (4 h × 6), 3,316,930,406 execs, ok |

Version 0.2.1 uses gohighlightgo v0.2.0, the first release with the fix. **None of these commits is v0.1.2, the version in
gopeekgo 0.1.0 and 0.2.0**: the library changed after it (words in two classes, `extends`). The panic concerns only definitions passed to `Register`, came
with a check that v0.1.2 does not have, and gopeekgo does not call `Register`. What v0.1.2 does have is a class that
depends on map order for a few words of Cassandra CQL and UnrealScript: their colour can differ between runs.
