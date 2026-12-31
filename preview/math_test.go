//go:build !nomath

package preview

import (
	"strings"
	"testing"

	gomdgo "github.com/polestorm/gomdgo/markdown"
)

func TestPageWritesFormulasAsMathML(t *testing.T) {
	src := "Inline $x^2$, a price of $5 and $6.\n\n$$\\frac{a}{b}$$\n\n```math\nE = mc^2\n```\n"
	out := string(Page([]byte(src), "x.md"))
	for _, want := range []string{
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><msup><mi>x</mi><mn>2</mn></msup></math>`,
		"a price of $5 and $6.",
		`display="block"><mfrac><mi>a</mi><mi>b</mi></mfrac>`,
		`<mi>E</mi><mo>=</mo><mi>m</mi><msup><mi>c</mi><mn>2</mn></msup>`,
		libraries + " + gomathgo · ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "language-math") || strings.Contains(out, "<script") {
		t.Errorf("a math block stayed code, or the page got a script:\n%s", out)
	}
}

// A formula outside the subset of gomathgo does not stop the page: its place is taken by the message and the
// source, escaped, and the rest of the document is still there.
func TestPageKeepsGoingAfterFormulaError(t *testing.T) {
	src := "before $\\foo{<b>}$ inline\n\n```math\n\\frac{a}\n```\n\nafter\n"
	out := string(Page([]byte(src), "x.md"))
	for _, want := range []string{
		`<span class="math-error"><strong>math, line 1: `,
		`<code>\foo{&lt;b&gt;}</code></span> inline`,
		`<span class="math-error display"><strong>math, line 3: `,
		"<p>after</p>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from the output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<b>") {
		t.Errorf("the source of a formula reached the page unescaped:\n%s", out)
	}
}

// A function for "math" among the code blocks would take fenced math blocks before Config.Math.
func TestAddMathKeepsMathBlocksForFormulas(t *testing.T) {
	cfg := gomdgo.Config{CodeBlocks: map[string]gomdgo.CodeBlockFunc{"math": diagram}}
	addMath(&cfg)
	if _, ok := cfg.CodeBlocks["math"]; ok || cfg.Math == nil {
		t.Error("addMath should remove a code block function for math and set Config.Math")
	}
}
