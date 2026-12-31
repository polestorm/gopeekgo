# 0008 Formulas with gomathgo, written as MathML, on by default

Status: accepted · 2026-12-31 (owner's decision on the proposal: formulas through gomathgo as MathML)

## Context

The README listed math as a weakness: QLMarkdown shows formulas and GoPeekGo did not. Since then gomdgo v0.2.0
recognises `$…$`, `$$…$$` and fenced `math` blocks and hands their text to a function of the caller
(`Config.Math`, gomdgo ADR 0019), and gomathgo v0.1.0 turns a subset of LaTeX into MathML Core and can also
typeset it as SVG with its own font. gomdgo ADR 0019 point 7 asks consumers to include formulas by default with a
`nomath` tag that removes them, as `nohighlight` does for highlighting here.

QLMarkdown 1.5.7, run as a black box on 2026-12-31 with the flags of `tools/internal/rival`, leaves the LaTeX in
the page (`\(x^2\)`, `\[…\]`) and adds MathJax 4.1.3, loaded from `cdn.jsdelivr.net` (or embedded: then every page
is about 1 MB). Without the network the source stays in the preview. It shows a fenced `math` block as code.

## Decision

1. gomdgo v0.2.2 and gomathgo v0.1.0 are added to `go.mod`, released versions as ADR 0001 requires.
2. Formulas are **on by default** (opt-out): `preview/math.go` (`//go:build !nomath`) sets `Config.Math`;
   `preview/nomath.go` (`//go:build nomath`) leaves the dollar sign as text and a `math` block as code. The
   build script and the tools take the tag in `TAGS` and `-tags`, as for `nohighlight`.
3. **MathML, not SVG.** WebKit, which shows the Quick Look preview, draws MathML Core itself, so the page needs
   no script and no font, a formula stays text (it can be selected and found), and it follows the colour of the
   text in the dark appearance. SVG would look the same everywhere but would add the 839 kB STIX Two Math font
   to the application.
4. A formula gomathgo cannot write does not stop the page, as with diagrams: its place is taken by the message
   with the line of the formula and its escaped source (`<span class="math-error">`, a block for a displayed
   formula). A panic in gomathgo is caught the same way.
5. A code block function registered for `math` would take fenced math blocks before `Config.Math`, so the adapter
   removes it (gohighlightgo has no language called `math` today).
6. The feature probe gets `testdata/features/math-block.md` and a rule that tells MathML in the page from a
   formula script in the preview.

## Consequences

- The README rows "Math" and "Scripts in the page" change, and math leaves the list of weaknesses. The subset of
  gomathgo is narrower than MathJax: on its corpus of Wikipedia formulas it converts 98% (its README); the rest
  show an error with the source.
- The application grows by about 0.2 MB and the start of the converter by about 0.1 ms (the tables of
  `gomathgo/formula`); in Quick Look this is paid once per extension process. Measured in `docs/testing.md`.
- How a formula looks depends on WebKit's MathML; it was checked on 2026-12-31 by rendering a sample page to PDF
  with `WKWebView`, in the light and dark appearance.
- The dark appearance gets a lighter red for diagram and formula errors; the dark red of gomermaidgo's stylesheet
  was hard to read there.
