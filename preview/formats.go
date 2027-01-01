package preview

import (
	"bytes"
	"fmt"
	"html"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	gomdgo "github.com/polestorm/gomdgo/markdown"
)

// maxSource is the number of bytes of a source file that are shown: the viewer gets slow on pages of many
// megabytes. A longer file is cut after a whole line and the page says so.
const maxSource = 2 << 20

// sourceExtensions maps a language of gohighlightgo to the file name extensions shown as source code (ADR
// 0006). macos/App-Info.plist declares a type for the extensions macOS does not know; the types of the others
// are listed in macos/Extension-Info.plist, and every extension such a type covers has to be here, as the page
// would be Markdown otherwise. A test compares the declared list.
var sourceExtensions = map[string]string{
	"abap":         "abap",
	"ada":          "ada adb ads",
	"agda":         "agda",
	"antlr":        "g4",
	"applescript":  "applescript",
	"arduino":      "ino",
	"asciidoc":     "adoc asciidoc",
	"asm":          "asm nasm s",
	"autohotkey":   "ahk",
	"autoit":       "au3",
	"awk":          "awk",
	"batch":        "bat cmd",
	"bibtex":       "bib",
	"bicep":        "bicep",
	"c":            "c h i l lm lmm lpp lxx pch y ym ymm ypp yxx yy",
	"cairo":        "cairo",
	"capnp":        "capnp",
	"clips":        "clp",
	"clojure":      "clj cljc cljs",
	"cmake":        "cmake",
	"cobol":        "cbl cob cpy",
	"coffeescript": "coffee",
	"commonlisp":   "el lisp",
	"cpp":          "c++ cc cp cpp cxx h++ hh hp hpp hxx ii inl ipp",
	"crystal":      "cr",
	"csh":          "csh tcsh",
	"csharp":       "cs csx",
	"css":          "css",
	"cuda":         "cu cuh",
	"cue":          "cue",
	"cypher":       "cypher",
	"cython":       "pxd pyx",
	"d":            "d",
	"dart":         "dart",
	"dfm":          "dfm fmx lfm",
	"diff":         "diff patch",
	"dockerfile":   "containerfile dockerfile",
	"dot":          "gv",
	"dts":          "dtsi",
	"ejs":          "ejs",
	"elixir":       "ex",
	"elm":          "elm",
	"erb":          "erb",
	"erlang":       "erl hrl",
	"fennel":       "fnl",
	"fish":         "fish",
	"fortran":      "f f03 f08 f77 f90 f95 for",
	"fsharp":       "fs fsi fsx",
	"gdscript":     "gd",
	"gherkin":      "feature",
	"gleam":        "gleam",
	"glsl":         "frag fragment fragsh fsh glsl vert vertex vs vsh",
	"go":           "go",
	"gotemplate":   "gotmpl tmpl",
	"graphql":      "gql graphql",
	"groovy":       "gradle groovy",
	"handlebars":   "handlebars hbs",
	"haskell":      "hs",
	"haxe":         "hx",
	"hcl":          "hcl tf tfvars",
	"hjson":        "hjson",
	"hlsl":         "hlsl",
	"idris":        "idr",
	"ini":          "cfg conf config desktop ini reg service",
	"innosetup":    "iss",
	"java":         "jav java",
	"javascript":   "cjs javascript js jscript jsx mjs",
	"jinja":        "j2 jinja jinja2 njk twig",
	"jq":           "jq",
	"json":         "geojson json jsonc ndjson",
	"json5":        "json5",
	"jsonnet":      "jsonnet libsonnet",
	"julia":        "jl",
	"kdl":          "kdl",
	"kotlin":       "kt kts",
	"kusto":        "kql",
	"latex":        "cls sty tex",
	"lean":         "lean",
	"less":         "less",
	"liquid":       "liquid",
	"llvm":         "ll",
	"lua":          "lua",
	"luau":         "luau",
	"make":         "gmk mak make mk",
	"metal":        "metal",
	"mojo":         "mojo",
	"mustache":     "mustache",
	"nim":          "nim nimble nims",
	"ninja":        "ninja",
	"nix":          "nix",
	"nsis":         "nsh nsi",
	"nushell":      "nu",
	"objectivec":   "m mm",
	"ocaml":        "ml mli",
	"odin":         "odin",
	"opencl":       "cl",
	"openscad":     "scad",
	"org":          "org",
	"pascal":       "dpk dpr lpr pas",
	"perl":         "pl pm",
	"php":          "ph3 ph4 php php3 php4 phtml",
	"pkl":          "pcf pkl",
	"plantuml":     "plantuml puml",
	"plpgsql":      "pgsql",
	"plsql":        "plsql",
	"powershell":   "ps1 psd1 psm1",
	"properties":   "properties",
	"protobuf":     "proto",
	"prql":         "prql",
	"puppet":       "pp",
	"purescript":   "purs",
	"python":       "py",
	"qml":          "qml",
	"r":            "r",
	"racket":       "rkt",
	"raku":         "raku",
	"reason":       "re rei",
	"rego":         "rego",
	"ron":          "ron",
	"rst":          "rst",
	"ruby":         "rb rbw",
	"rust":         "rs",
	"sas":          "sas",
	"scala":        "sc scala",
	"scheme":       "scm ss",
	"scss":         "scss",
	"sh":           "bash command ksh sh tool zsh",
	"smithy":       "smithy",
	"sml":          "sml",
	"solidity":     "sol",
	"sparql":       "rq sparql",
	"sql":          "sql",
	"starlark":     "bzl star",
	"svelte":       "svelte",
	"swift":        "swift",
	"tcl":          "tcl",
	"textile":      "textile",
	"thrift":       "thrift",
	"toml":         "toml",
	"tsql":         "tsql",
	"turtle":       "ttl",
	"typescript":   "cts ts tsx",
	"typst":        "typ",
	"vala":         "vala vapi",
	"vb":           "bas vb vbs",
	"verilog":      "sv svh v vh",
	"vhdl":         "vhd vhdl",
	"vim":          "vim",
	"vue":          "vue",
	"vyper":        "vy",
	"wgsl":         "wgsl",
	"xml":          "entitlements storyboard xib xml xsd xsl xslt",
	"xquery":       "xq xquery xqy",
	"yaml":         "yaml yml",
	"yang":         "yang",
	"zig":          "zig",
}

// languageOf maps an extension without the dot to its language.
var languageOf = func() map[string]string {
	m := map[string]string{}
	for lang, extensions := range sourceExtensions {
		for _, ext := range strings.Fields(extensions) {
			m[ext] = lang
		}
	}
	return m
}()

// File returns the preview page of a file called name with the content src. The extension of the name
// selects the kind of page: .mmd and .mermaid are one Mermaid diagram, the extensions of source code give
// highlighted code, and everything else is Markdown, as in Page. Like Page, it never fails.
func File(src []byte, name string) []byte {
	return file(src, name, nil)
}

// FileAt is File for the file at path: the title is the last element of the path, and a Markdown page
// embeds the local images of the document, as PageIn does.
func FileAt(src []byte, path string) []byte {
	return file(src, filepath.Base(path), &images{dir: filepath.Dir(path)})
}

func file(src []byte, name string, local *images) []byte {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ext == "mmd" || ext == "mermaid" {
		return single(src, name, diagramFile)
	}
	if lang, ok := sourceLanguage(name, ext, src); ok {
		return single(src, name, func(text []byte) []byte { return sourceFile(text, lang) })
	}
	return markdownPage(decode(src), name, local)
}

func sourceLanguage(name, ext string, src []byte) (lang string, ok bool) {
	switch base := strings.ToLower(filepath.Base(name)); {
	case base == "makefile" || base == "gnumakefile":
		return "make", true
	case ext == "config" && bytes.HasPrefix(bytes.TrimSpace(decode(src)), []byte("<")):
		return "xml", true
	}
	lang, ok = languageOf[ext]
	return lang, ok
}

// single builds a page whose whole content is one block made by render.
func single(src []byte, title string, render func([]byte) []byte) (out []byte) {
	defer func() {
		if r := recover(); r != nil {
			out = failure(title, fmt.Sprintf("panic: %v", r), string(debug.Stack()))
		}
	}()
	start := time.Now()
	body := render(decode(src))
	return page(title, body, len(src), time.Since(start))
}

func diagramFile(text []byte) []byte {
	out, _ := diagram(gomdgo.CodeBlock{Lang: "mermaid", Code: text, Line: 1}) // the error is always nil
	return out
}

func sourceFile(text []byte, lang string) []byte {
	if bytes.IndexByte(text, 0) >= 0 {
		return []byte("<p>This is a binary file, not source code.</p>\n")
	}
	var note string
	if len(text) > maxSource {
		note = fmt.Sprintf("<p>Only the beginning of the file is shown (%d of %d bytes).</p>\n", maxSource, len(text))
		text = text[:maxSource]
		if i := bytes.LastIndexByte(text, '\n'); i >= 0 {
			text = text[:i+1]
		}
	}
	return append([]byte(note), sourceBlock(gomdgo.CodeBlock{Lang: lang, Code: text, Line: 1})...)
}

// plainBlock writes a block as text without colours.
func plainBlock(b gomdgo.CodeBlock) []byte {
	return []byte("<pre><code>" + html.EscapeString(string(b.Code)) + "</code></pre>\n")
}
