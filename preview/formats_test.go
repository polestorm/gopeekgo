package preview

import (
	"bytes"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestFileSelectsPageByExtension(t *testing.T) {
	const flow = "flowchart TD\n  A --> B\n"
	for _, c := range []struct{ name, src, want string }{
		{"a.mmd", flow, "<svg"},
		{"A.MERMAID", flow, "<svg"},
		{"a.mmd", "no such diagram\n", "diagram-error"},
		{"a.go", "package main // <b>\n", "&lt;b&gt;"},
		{"a.yaml", "# heading\n", "# heading"},
		{"a.xml", "<a b=\"1\">x</a>\n", "&lt;"},
		{"a.py", "# heading\n", "# heading"},
		{"Makefile", "# heading\n", "# heading"},
		{"web.config", "<a/>\n", "&lt;a"},
		{"a.pas", "{ za\xbf\xf3\xb3\xe6 g\xea\x9cl\xb9 }\n", "zażółć gęślą"},
		{"a.xml", "<?xml version=\"1.0\" encoding=\"ISO-8859-2\"?><a>g\xea\xb6l\xb1</a>", "gęślą"},
		{"a.md", "# heading\n", "<h1"},
		{"a.md", "g\xea\xb6l\xb1\n", "gęślą"},
		{"a.markdown", "# heading\n", "<h1"},
		{"stdin", "# heading\n", "<h1"},
		{"a.go", "\x7fELF\x00\x01", "binary file"},
		{"a.reg", "\xff\xfek\x00e\x00y\x00", "key"},
		{"a.go", "", "<pre"},
	} {
		page := File([]byte(c.src), c.name)
		_, body, _ := bytes.Cut(page, []byte("<main>"))
		if !strings.Contains(string(body), c.want) {
			t.Errorf("%s: no %q in %.300s", c.name, c.want, body)
		}
	}
}

func TestFileCutsLongSource(t *testing.T) {
	src := bytes.Repeat([]byte("x = 1\n"), maxSource/6+100)
	page := File(src, "a.lua")
	if !bytes.Contains(page, []byte("Only the beginning")) {
		t.Error("a cut file is not marked")
	}
}

// The extensions declared to macOS are those the page knows, without the ones whose type macOS declares.
func TestDeclaredExtensionsMatch(t *testing.T) {
	data, err := os.ReadFile("../macos/App-Info.plist")
	if err != nil {
		t.Fatal(err)
	}
	_, part, ok := strings.Cut(string(data), "com.polestorm.gopeekgo.source")
	if !ok {
		t.Fatal("no source type in App-Info.plist")
	}
	_, part, _ = strings.Cut(part, "public.filename-extension")
	var declared, known []string
	for _, m := range regexp.MustCompile(`<string>([^<]+)</string>`).FindAllStringSubmatch(part, -1) {
		declared = append(declared, m[1])
	}
	system := map[string]bool{}
	for _, ext := range strings.Fields(`ada adb ads applescript bash c c++ cc cfg cl clp command config cp cpp csh css cxx diff entitlements f f77 f90 f95 for frag fragment fragsh fs fsh geojson glsl gmk h h++ hh hlsl hp hpp hxx i ii ini inl ipp jav java javascript js jscript json ksh l ll lm lmm lpp lxx m mak make metal mjs mk mm nasm ndjson pas patch pcf pch ph3 ph4 php php3 php4 phtml pkl pl pm proto py r rb rbw s sh sql storyboard swift tcsh toml tool ts tsx vert vertex vs vsh xib xml y yaml ym yml ymm ypp yxx yy zsh`) {
		system[ext] = true
	}
	total := 0
	for _, extensions := range sourceExtensions {
		for _, ext := range strings.Fields(extensions) {
			total++
			if !system[ext] {
				known = append(known, ext)
			}
		}
	}
	if total != len(languageOf) {
		t.Errorf("an extension is listed for two languages: %d listed, %d distinct", total, len(languageOf))
	}
	sort.Strings(declared)
	sort.Strings(known)
	if strings.Join(declared, " ") != strings.Join(known, " ") {
		t.Errorf("declared: %v\nknown: %v", declared, known)
	}
}
