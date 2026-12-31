//go:build nomath

package preview

import (
	"strings"
	"testing"
)

func TestPageWithoutMath(t *testing.T) {
	out := string(Page([]byte("Inline $x^2$.\n\n```math\nE = mc^2\n```\n"), "x.md"))
	if strings.Contains(out, "<math") || strings.Contains(out, "gomathgo") ||
		!strings.Contains(out, "Inline $x^2$.") || !strings.Contains(out, `<code class="language-math">E = mc^2`) {
		t.Errorf("with the nomath tag a dollar should be text and a math block a code block:\n%s", out)
	}
}
