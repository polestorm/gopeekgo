# Changelog

## v0.3.0 (2027-01-01)

### Added

- YAML front matter is shown above the text as a block of metadata instead of a rule and a heading, and emoji
  shortcodes such as `:smile:` become emoji, with the 1913 names of gemoji (ADR 0009).
- Images with a relative or absolute file path are read from the disk and embedded in the page, so the
  preview shows them; a file that is not a picture, or larger than 16 MiB, keeps its address. The extension
  gets read-only access to the home folder for this. `gopeekgo-render file.md` embeds them too.
- `preview.FileAt` and `preview.PageIn`, which embed local images; `File` and `Page` keep the addresses.

### Changed

- gomdgo v0.3.0.

## v0.2.2 (2026-12-31)

### Added

- Formulas (ADR 0008): `$…$` in a line, `$$…$$` and fenced ` ```math ` blocks displayed, written as MathML by
  gomathgo v0.1.0 and drawn by WebKit; the page still has no script. A formula gomathgo cannot write is replaced
  by the message, its line and its source. The `nomath` tag builds without formulas.

### Changed

- gomdgo v0.2.2: the fixes of three releases (code spans, table rows ending with a backslash, footnote
  back-links, extended autolinks); none of the pages of this repository's files changes.
- gomermaidgo v0.3.1: the label of a flowchart node with a link is blue and underlined.
- In the dark appearance, diagram and formula errors are a lighter red.

## v0.2.1 (2026-12-14)

### Changed

- gomermaidgo v0.3.0: very dense graphs are drawn several times faster; `click … href` makes a flowchart node a link in
  the page, but Quick Look does not open such links, as it does not open other links to local files.
- gohighlightgo v0.2.0: the colours of a few words of Cassandra CQL and UnrealScript no longer differ between runs.

## v0.2.0 (2026-12-13)

### Added

- Previews of Mermaid files (`.mmd`, `.mermaid`) and of source code with colours, about 300 extensions (ADR 0006);
  `preview.File` chooses the page by the extension, and `gopeekgo-render` uses it.
- Text in windows-1250, ISO-8859-2 and UTF-16 with a byte order mark.

### Changed

- gomermaidgo v0.2.0: all 33 Mermaid diagram types, better placed edge labels, the same drawing on every run.
- Requires Go 1.26 (ADR 0007).

## v0.1.0 (2026-11-26)

First release: the Quick Look preview of Markdown with Mermaid diagrams and highlighted code.
