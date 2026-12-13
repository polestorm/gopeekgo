package preview

import "testing"

func TestDecode(t *testing.T) {
	const text = "Zażółć gęślą jaźń, ŚĄŹ"
	for name, src := range map[string]string{
		"UTF-8":             text,
		"UTF-8 with a mark": "\xef\xbb\xbf" + text,
		"windows-1250":      "Za\xbf\xf3\xb3\xe6 g\xea\x9cl\xb9 ja\x9f\xf1, \x8c\xa5\x8f",
		"ISO-8859-2":        "Za\xbf\xf3\xb3\xe6 g\xea\xb6l\xb1 ja\xbc\xf1, \xa6\xa1\xac",
	} {
		if got := string(decode([]byte(src))); got != text {
			t.Errorf("%s: %q", name, got)
		}
	}
	for src, want := range map[string]string{
		"g\xb9ska":        "gąska", // only ą: windows-1250
		"g\xb1ska":        "gąska", // only ą: ISO-8859-2
		"ąęść \xff":       "ąęść \xff",
		"\x7fELF\x00\xb9": "\x7fELF\x00\xb9",
		`<?xml version="1.0" encoding="windows-1252"?>` + "\xe8": `<?xml version="1.0" encoding="windows-1252"?>è`,
	} {
		if got := string(decode([]byte(src))); got != want {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
}
