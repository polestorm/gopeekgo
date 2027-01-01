package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	gomdgo "github.com/polestorm/gomdgo/markdown"
)

func TestFrontMatterIsMetadata(t *testing.T) {
	out := string(Page([]byte("---\ntitle: <x>\n---\n\nText.\n"), "x.md"))
	for _, want := range []string{
		"<pre class=\"front-matter\"><code class=\"language-yaml\">title: &lt;x&gt;\n</code></pre>",
		"<p>Text.</p>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<h2") || strings.Contains(out, "<hr") {
		t.Errorf("front matter read as Markdown:\n%s", out)
	}
}

func TestShortcodes(t *testing.T) {
	out := string(Page([]byte("A :smile: :+1: :no_such_name: `:smile:` 10:30:00\n"), "x.md"))
	for _, want := range []string{"A 😄 👍 :no_such_name: <code>:smile:</code> 10:30:00"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the output:\n%s", want, out)
		}
	}
}

func TestEmojiTable(t *testing.T) {
	if n := len(emojiTable); n < 1800 {
		t.Errorf("emojiTable has %d names, want the whole gemoji list", n)
	}
	for name, want := range map[string]string{"smile": "😄", "+1": "👍", "heart": "❤️", "tada": "🎉"} {
		if got := emojiTable[name]; got != want {
			t.Errorf("emojiTable[%q] = %q, want %q", name, got, want)
		}
	}
}

// png is the smallest valid PNG signature followed by bytes that do not matter to the preview.
const png = "\x89PNG\r\n\x1a\nrest"

func TestLocalImagesAreEmbedded(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("doc/a.png", png)
	write("doc/sub/my pic.png", png)
	write("up.png", png)
	write("doc/secret.txt", "key")
	write("doc/fake.png", "not a picture")
	write("doc/d.svg", "<?xml version=\"1.0\"?>\n<svg xmlns=\"http://www.w3.org/2000/svg\"/>")
	src := "![a](a.png) ![b](sub/my%20pic.png) ![c](<sub/my pic.png>) ![d](../up.png) ![e](d.svg) " +
		"![f](a.png?x=1#y) ![g](" + filepath.ToSlash(filepath.Join(dir, "up.png")) + ")\n\n" +
		"![k](secret.txt) ![l](fake.png) ![m](missing.png) ![n](https://example.org/a.png) ![o](sub)\n"
	out := string(FileAt([]byte(src), filepath.Join(dir, "doc", "x.md")))
	data := `src="data:image/png;base64,iVBORw0KGgpyZXN0"`
	if n := strings.Count(out, data); n != 6 {
		t.Errorf("%d images embedded as PNG, want 6:\n%s", n, out)
	}
	for _, want := range []string{
		`src="data:image/svg+xml;base64,`,
		`src="secret.txt"`, `src="fake.png"`, `src="missing.png"`, `src="https://example.org/a.png"`, `src="sub"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "a2V5") { // "key" in base64
		t.Errorf("a file that is not a picture reached the page:\n%s", out)
	}
	if plain := string(File([]byte(src), "x.md")); strings.Contains(plain, "data:image") {
		t.Errorf("File embedded an image without a directory:\n%s", plain)
	}
}

func TestImageLimits(t *testing.T) {
	dir := t.TempDir()
	big := png + strings.Repeat("x", maxImage)
	if err := os.WriteFile(filepath.Join(dir, "big.png"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	out := string(PageIn([]byte("![a](big.png)\n"), "x.md", dir))
	if !strings.Contains(out, `src="big.png"`) {
		t.Errorf("an image over maxImage was embedded")
	}

	m := &images{dir: dir, total: maxImages - 4}
	if err := os.WriteFile(filepath.Join(dir, "a.png"), []byte(png), 0o644); err != nil {
		t.Fatal(err)
	}
	if src, _ := m.source(imageOf("a.png")); src != "" {
		t.Errorf("an image past maxImages of the page was embedded")
	}
}

func TestLocalPath(t *testing.T) {
	for dest, want := range map[string]string{
		"a.png": "a.png", "./a.png": "a.png", "../a.png": "../a.png", "a%20b.png": "a b.png", "a.png#x": "a.png",
		"/abs/a.png": "/abs/a.png", "https://x/a.png": "", "data:image/png;base64,AA": "", "//host/a.png": "",
		"file:///a.png": "", "javascript:x": "", "": "", "?x": "", "dir/a:b.png": "dir/a:b.png",
	} {
		got, ok := localPath(dest)
		if ok {
			got = filepath.ToSlash(filepath.Clean(got))
		}
		if want != "" {
			want = filepath.ToSlash(filepath.Clean(want))
		}
		if got != want || ok != (want != "") {
			t.Errorf("localPath(%q) = %q, %v; want %q", dest, got, ok, want)
		}
	}
}

func imageOf(dest string) gomdgo.Image { return gomdgo.Image{Destination: dest} }
