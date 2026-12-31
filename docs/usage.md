# Usage

[← README](../README.md)

## The Quick Look extension

Requires macOS 13 or newer, Go 1.26 or newer with cgo, and the Xcode command line tools. No Xcode project is
needed.

```sh
macos/build.sh install                     # build, copy to ~/Applications/GoPeekGo.app, register the extension
TAGS=nohighlight macos/build.sh install    # the same without syntax highlighting (about 0.5 MB smaller)
TAGS=nomath macos/build.sh install         # the same without formulas (about 0.2 MB smaller)
macos/build.sh uninstall                   # unregister and remove
qlmanage -p README.md                      # show a preview without Finder
```

The application, GoPeekGo, is built for the architecture of the machine and signed ad hoc, for use on that machine. Its
only job is to carry the extension; it shows a short note when opened. The footer of every preview ("GoPeekGo 0.2.2 · …") names the
version and the libraries, so you can tell which preview you are looking at.

macOS uses one preview extension per file type. If another Markdown preview is installed, turn it off in System
Settings (General → Login Items & Extensions → Quick Look), or for example:

```sh
pluginkit -m -A -p com.apple.quicklook.preview                # + means on, - means off
pluginkit -e ignore -i org.sbarex.QLMarkdown.QLExtension      # QLMarkdown off
pluginkit -e use    -i org.sbarex.QLMarkdown.QLExtension      # back on
qlmanage -r
```

## File types

- Markdown: `.md`, `.markdown`.
- Mermaid: `.mmd`, `.mermaid`, the whole file as one diagram.
- Source code, with colours: 297 extensions, both those macOS has no preview for (`.go`, `.rs`, `.cs`, `.kt`, `.yaml`,
  `.toml`, `.css`) and those it shows as plain text (`.py`, `.js`, `.json`, `.swift`, `.c`, `.java`, `.sql`, `.xml`,
  `.pas`). The full list is in [`preview/formats.go`](../preview/formats.go).

HTML, SVG, CSV, `.txt` and property lists stay with the system preview. `.ts` is not covered, because macOS takes it for a
video ([ADR 0006](adr/0006-mermaid-and-source-files.md)).

Files are read as UTF-8, or UTF-16 with a byte order mark. Other text is read as windows-1250 or ISO-8859-2: an XML
declaration decides (it can also name windows-1252 or ISO-8859-1), and without one the Polish letters in the text.

## The command line

`gopeekgo-render` writes the page the extension returns, so the preview can be opened in a browser, compared or
measured. It runs anywhere Go runs; it needs no cgo.

```sh
go install github.com/polestorm/gopeekgo/cmd/gopeekgo-render@latest
gopeekgo-render notes.md > notes.html
gopeekgo-render < notes.md > notes.html
gopeekgo-render diagram.mmd > diagram.html     # the extension selects the kind of page
gopeekgo-render -version
go install -tags nohighlight github.com/polestorm/gopeekgo/cmd/gopeekgo-render@latest   # without highlighting
go install -tags nomath github.com/polestorm/gopeekgo/cmd/gopeekgo-render@latest        # without formulas
```

## What the page contains

- CommonMark 0.31.2 with the GFM extensions (tables, task lists, strikethrough, autolinks), GitHub alerts,
  footnotes and heading identifiers, from gomdgo.
- Mermaid diagrams drawn as SVG by gomermaidgo; a diagram with an error is replaced by the message, its line
  number and the source of the block.
- Code blocks in any of the 298 languages of gohighlightgo, coloured with its `auto` theme; a block in an
  unknown language stays plain text.
- Formulas in LaTeX, `$…$` in a line, `$$…$$` and fenced ` ```math ` blocks displayed, written as MathML by
  gomathgo and drawn by WebKit, with no script and no font in the page. `$5 and $10` stays text. A formula outside
  the subset of gomathgo is replaced by the message, its line number and its source. A dollar sign that should
  stay text next to another one is written `\$`.
- Text in a centred column of 860 pixels; tables, code blocks and diagrams wider than that grow evenly up to
  the width of the window, so widening the Quick Look window gives them room.
- Light and dark appearance, following the system.
- Printing (from a browser, with the page of `gopeekgo-render`): light colours always, long code lines wrapped,
  wide tables shrunk to the page, diagrams scaled to its width.
- Relative links to other files do not open: Quick Look gives an extension that returns a page no way to say where
  the document is or to handle a click.
- Raw HTML from the document is shown as text, and `javascript:` links are removed. The page has no scripts;
  its stylesheet, diagrams and formulas are inline.

Not yet: images with relative paths, emoji shortcodes, YAML front matter as metadata, a universal binary.

## Go package

`github.com/polestorm/gopeekgo/preview` builds the page: `preview.Page(src, title)` returns a complete HTML
document and never fails; `preview.File(src, name)` also handles Mermaid and source files, by the extension. The API may change before version 1.0.
