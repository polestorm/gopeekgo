# 0009 Front matter, emoji shortcodes and local images

Status: accepted · 2027-01-01 (owner's decision: use the new options of gomdgo v0.3.0 in the preview)

## Context

The comparison in the README listed three things QLMarkdown 1.5.7 does and GoPeekGo did not: YAML front matter
came out as a thematic break and a heading, `:smile:` stayed text, and an image with a relative path was not
shown, because a Quick Look preview built from data has no base address to load it from. gomdgo v0.3.0 added
the library side, all opt-in (gomdgo ADR 0023): `Enable: FrontMatter` with `Document.FrontMatter()`,
`Config.Shortcodes` with the table of names left to the caller, and `Config.Images`, which may return a
`data:image/` URL.

A trial on 2026-12-31 (outside the repository) checked the sandbox of the extension: with the entitlements of
v0.2.2 (`app-sandbox` and `files.user-selected.read-only`) reading a file next to the document fails; with the
temporary exception `files.home-relative-path.read-only` for `/` it succeeds in the same folder, a subfolder and
the parent folder. In the page a `data:image/png;base64` source is shown; a plain relative source is not.

## Decision

1. **Front matter** is turned on and shown above the text as it is written, escaped, in a muted block
   (`<pre class="front-matter"><code class="language-yaml">`). The preview does not read YAML; it only keeps the
   block from being taken for Markdown.
2. **Emoji shortcodes** use the names of gemoji (GitHub's own list, MIT license, in `NOTICE`) at a pinned
   commit. `go run ./tools/emoji` downloads `db/emoji.json` of that commit, checks its SHA-256 and writes
   `preview/emoji_table.go` (1913 names, about 96 kB of source). An unknown name stays text; gomdgo escapes the
   replacement and leaves code, autolinks and link destinations alone.
3. **Local images** are read while the page is built and embedded as `data:` URLs. `preview.FileAt(src, path)`
   and `preview.PageIn(src, title, dir)` do it; `File` and `Page` keep the addresses, so they touch no file. The
   bridge now takes the path of the document instead of its name. A destination with a scheme or a host stays
   as it is; a query and a fragment are left out and percent escapes decoded. A file is embedded only when its
   first bytes are those of a picture WebKit shows (PNG, JPEG, GIF, WebP, BMP, TIFF, AVIF, HEIC; SVG by the
   `.svg` extension and an `<svg` element near the start), so a document cannot pull a text file or a key next
   to it into the page. The limits are 16 MiB for one image and 64 MiB for all images of a page; an image past
   them keeps its address.
4. The extension gets the entitlement `com.apple.security.temporary-exception.files.home-relative-path.read-only`
   for `/`: read-only access to the home folder. It cannot write, it has no network, and the page has no script,
   so what it reads can only be shown in the preview. Documents outside the home folder (other volumes) still
   show no local images. The App Store would not accept this exception; GoPeekGo is not distributed there.

## Consequences

- The three rows of the comparison now come out of `tools/features` the same as QLMarkdown's.
- The executable grows by the emoji table; the size rows are measured again with `tools/bench`.
- A page with large pictures is larger in memory, by about 4/3 of their size.
- For the folders macOS protects (Documents, Desktop, Downloads) the system asks the user once, on the first
  image read there, whether GoPeekGo may open files in the folder; the preview waits for the answer. With
  "Don't Allow" images there keep their addresses, as in v0.2.2.
