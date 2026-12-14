# Changelog

## Unreleased

### Changed

- gomermaidgo v0.3.1: the label of a flowchart node with a link is blue and underlined.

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
