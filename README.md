# GoPeekGo

GoPeekGo (module `gopeekgo`) is a Quick Look preview of Markdown files on macOS, rendered in pure Go: select a
`.md` file in Finder and press Space. [gomdgo](https://github.com/polestorm/gomdgo) turns CommonMark and GFM into HTML,
[gomermaidgo](https://github.com/polestorm/gomermaidgo) draws ` ```mermaid ` blocks as SVG and
[gohighlightgo](https://github.com/polestorm/gohighlightgo) colours the code and
[gomathgo](https://github.com/polestorm/gomathgo) writes LaTeX formulas as MathML, all inside the extension: no
JavaScript, no helper process, no network. It also previews Mermaid files (`.mmd`, `.mermaid`) and, with colours,
source files such as `.go`, `.py`, `.json`, `.xml` or `.yaml` ([file types](docs/usage.md#file-types)).

```sh
macos/build.sh install                                                # the Quick Look extension
go install github.com/polestorm/gopeekgo/cmd/gopeekgo-render@latest   # the same page from the command line
```

## Why GoPeekGo

Compared with a popular free and open-source competitor (details in [Comparison](#comparison)):

- **Fast**: 76–99% less time than the competitor's converter on the five test inputs.
- **Small**: an 87% smaller application, and 22–57% less memory on every input.
- **No scripts in the preview**: diagrams are drawn as SVG, code is highlighted and formulas are written as
  MathML while the page is built, so the page has no `<script>` and loads no library from the network; formulas
  show without a network too.
- **Safe by default**: raw HTML from the document is shown as text and `javascript:` links are removed.
- **Shows its own errors**: a diagram or a formula that cannot be drawn is replaced by the message, its line
  number and its source; the rest of the page is still shown.

Where it is weaker than the competition: no settings, front matter shown as written rather than as a table, and formulas only in the
LaTeX subset of gomathgo, narrower than MathJax. It is built from source for the architecture of the machine and
signed ad hoc, and its extension executable is 54% larger.

## Contents

- [Why GoPeekGo](#why-gopeekgo) · [Comparison](#comparison) · [Documentation](#documentation) ·
  [License](#license)
- [Usage](docs/usage.md): installing, turning another Markdown preview off, the command line, building without
  highlighting
- [How the comparison was measured](docs/benchmark.md): the input files, the two commands behind the table and
  what the numbers do not show

## Comparison

| | GoPeekGo 0.2.2 + ADR 0009[^medals] | QLMarkdown 1.5.7 |
|---|:---:|:---:|
| Application on disk[^size] | 8.5 MB 🥇 | 63.9 MB |
| Extension executable, arm64 | 8.4 MB | 5.4 MB 🥇 |
| Time, 24 kB document[^bench] | 4.7 ms 🥇 | 22.6 ms |
| Time, 0.2 kB with a diagram | 4.4 ms 🥇 | 18.2 ms |
| Time, 1.3 MB document | 19.0 ms 🥇 | 214.6 ms |
| Time, 15 kB of code in 19 languages | 4.6 ms 🥇 | 49.4 ms |
| Time, 1.3 MB of code | 33 ms 🥇 | 2,226 ms |
| Peak memory, 24 kB document | 9.4 MB 🥇 | 21.8 MB |
| Peak memory, 1.3 MB document | 34.3 MB 🥇 | 59.7 MB |
| Peak memory, 1.3 MB of code | 44.7 MB 🥇 | 57.3 MB |
| Tables, task lists, strikethrough, `www.` links, footnotes, heading identifiers[^feat] | yes | yes |
| Syntax highlighting | yes | yes |
| GitHub alerts (`> [!NOTE]`) | yes | yes |
| Mermaid diagrams | drawn as SVG while the page is built | drawn by Mermaid.js in the preview |
| Mermaid diagram types[^types] | 33 of 33 | all of Mermaid 12.0 |
| Scripts in the page | none 🥇 | Mermaid.js and MathJax, from `cdn.jsdelivr.net` (or embedded, a setting) |
| Math (`$…$`, `$$…$$`)[^math] | MathML written while the page is built | MathJax in the preview |
| Math block (` ```math `) | yes 🥇 | shown as code |
| YAML front matter | shown as metadata | shown as metadata |
| Emoji shortcodes (`:smile:`) | yes | yes |
| Image with a relative path[^img] | embedded in the page | embedded in the page |
| `<script>` in the source | shown as text | shown as text |
| Other raw HTML (`<b>`) | shown as text | rendered |
| `javascript:` link | removed 🥇 | kept |
| Settings | none | many, in its application 🥇 |
| Architectures | the building machine's | universal (arm64 + x86_64) 🥇 |
| Distribution | built from source, signed ad hoc | notarized, Developer ID 🥇 |
| License | Apache 2.0 | GPL 3.0 |
| GitHub popularity[^pop] | new | 3,795 stars, 124 forks 🥇 |

To repeat the comparison, see [docs/benchmark.md](docs/benchmark.md). If you maintain QLMarkdown and get
different results, please open an issue.

[^medals]: 🥇 marks the better value where one is better whatever the reader prefers; rows where the two are
    equal or where it is a matter of taste have none.
[^size]: Sum of the file sizes in the application: for GoPeekGo built from this repository by the measuring tool,
    for QLMarkdown as installed. The executable row compares the arm64 slice of QLMarkdown's universal file.
[^bench]: Whole process of each project's command-line converter (`gopeekgo-render`, which writes exactly the
    page the extension returns, and `qlmarkdown_cli` from the QLMarkdown bundle) on the frozen files in
    [`testdata/bench/`](testdata/bench/); median of 15 runs, peak memory from `getrusage`. `go run ./tools/bench`,
    2027-01-01, Apple M4. GoPeekGo's time includes drawing the diagram; QLMarkdown's does not, because
    Mermaid.js draws it later in the preview. [More](docs/benchmark.md)
[^feat]: The feature rows come from `go run ./tools/features`: one small file per feature in
    [`testdata/features/`](testdata/features/), converted by both programs, and a fixed rule that reads the page.
    QLMarkdown runs with a fixed set of flags, the same on every machine
    ([`tools/internal/rival`](tools/internal/rival/rival.go)), so the settings saved in its application do not
    matter.
[^types]: Mermaid 12.2 recognises 33 diagram types; gomermaidgo v0.3.1 draws all of them, in a documented subset of the syntax
    ([its comparison](https://github.com/polestorm/gomermaidgo#comparison)). QLMarkdown runs Mermaid 12.0 itself.
[^math]: GoPeekGo writes the subset of LaTeX that gomathgo knows (98% of the Wikipedia formulas in
    [its comparison](https://github.com/polestorm/gomathgo#comparison)); a formula outside it shows an error with
    its source. MathJax knows more of LaTeX, but without the network (the default setting loads it from a CDN)
    the source stays in the preview.
[^img]: A Quick Look preview built from data cannot load a file, so GoPeekGo reads the picture and writes it into the
    page (ADR 0009). macOS asks once per protected folder (Documents, Desktop, Downloads) whether GoPeekGo may
    read it.
[^pop]: Stars and forks on 2026-11-25. The last release of QLMarkdown is from 2026-10-02. Architectures,
    distribution and license were checked with `lipo`, `spctl` and the GitHub API on the same day.

## Documentation

- [`docs/usage.md`](docs/usage.md): installing and using the preview and the command.
- [`docs/benchmark.md`](docs/benchmark.md): how the comparison is measured, with the input files.
- [`docs/testing.md`](docs/testing.md): tests and the results of every measurement.
- [`docs/adr/`](docs/adr/): decisions; [`docs/roadmap.md`](docs/roadmap.md): what is done and what is next;
  [`docs/CHANGELOG.md`](docs/CHANGELOG.md): the changes in each version.

## License

Apache License 2.0, see `LICENSE` and `NOTICE`. The built application and command include the Arimo and Noto
Emoji typefaces through gomermaidgo, under the SIL Open Font License 1.1; `NOTICE` says where their license
texts are, and `macos/build.sh` puts them into the application.
