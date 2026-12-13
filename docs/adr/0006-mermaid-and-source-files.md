# 0006 Previews of Mermaid and source files

Status: accepted · 2026-12-12 (owner's request: Mermaid files, the languages macOS does not preview and
those it shows as plain text)

## Context

The extension handled only Markdown (`.md` and `.markdown`, one system type), although the libraries inside it
draw diagrams and colour 298 languages. Quick Look chooses an extension by the type of the file, and macOS has no
type for `.mmd`, `.go`, `.rs` and many others.

Checked on macOS 27.0 (2026-12-12) with the type the system gives to each extension and with a thumbnail from
`qlmanage -t`, taken as a sign that the system can draw the file:

- no type, no preview: most of the languages (187 extensions chosen from the names gohighlightgo accepts);
- a type, but no thumbnail: `.css`, `.ini`, `.cfg`, `.toml`, `.yaml`, `.yml`;
- drawn by the system as plain text: `.py`, `.js`, `.tsx`, `.json`, `.swift`, `.c`, `.java`, `.sql`, `.sh` and others.

## Decision

1. `preview.File(src, name)` chooses the page by the extension: one Mermaid diagram, highlighted source code, or
   Markdown. The extension and `gopeekgo-render` both use it; `preview.Page` stays for Markdown.
2. The application declares two types: `com.polestorm.gopeekgo.mermaid` (`.mmd`, `.mermaid`) and
   `com.polestorm.gopeekgo.source` (one type for all source extensions, because the language comes from the name).
   They are imported declarations, so a type declared by the owner of a format wins.
3. The extension also takes the system types of CSS, INI, TOML and YAML.
4. The extension also takes the system types of source code that macOS shows as plain text (Python, JavaScript, JSON,
   Swift, C, SQL, XML and others). HTML, SVG, CSV and TSV, plain text, logs and property lists stay with the system. Every
   extension covered by a type taken this way has a language in `preview/formats.go`.
5. A source file over 2 MiB is cut, with a note; a binary file gets a note; UTF-16 with a byte order mark is read.
6. Text that is not valid UTF-8 is read as windows-1250 or ISO-8859-2 (owner's request): the XML declaration decides,
   otherwise the bytes of Ą Ś Ź ą ś ź, in which the two differ.

## Consequences

- The encoding is a guess: text in another one (Chinese, Japanese, DOS code page 852) shows wrong letters.
- `.fs` is read as F#, `.m` as Objective-C and `.h` as C; lex and yacc files are coloured as C.
- `.ts` is not covered: macOS takes it for an MPEG-2 video. `.mts`, `.edn` and `.exs` belong to other formats too.
- If another application exports its own type for one of the extensions, that type has to be added to
  `QLSupportedContentTypes`.
- `.mmd` is also used by MultiMarkdown; such a file shows an error and its source.
- Files without an extension (`Dockerfile`) are not covered, except makefiles, which have a system type.
- System Settings turns the whole extension on or off, not single formats.
