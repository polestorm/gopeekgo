# Changelog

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
