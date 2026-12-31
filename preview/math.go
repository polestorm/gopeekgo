//go:build !nomath

// Formulas with gomathgo, on by default; the nomath build tag turns them off (nomath.go). gomdgo finds $…$,
// $$…$$ and fenced math blocks and hands their text to formula, which writes MathML Core; WebKit draws it, so
// the page still has no script and no font of its own.
package preview

import (
	"fmt"

	"github.com/polestorm/gomathgo/formula"
	gomdgo "github.com/polestorm/gomdgo/markdown"
)

// mathLibrary names gomathgo in the footer.
const mathLibrary = " + gomathgo"

// addMath turns formulas on. A code block function registered for "math" would take a fenced math block
// before Config.Math does, so none is kept.
func addMath(cfg *gomdgo.Config) {
	delete(cfg.CodeBlocks, "math")
	cfg.Math = formulaMathML
}

// formulaMathML writes one formula. An error does not stop the preview, as with diagrams: the message with
// the place of the formula and its source take its place.
func formulaMathML(m gomdgo.Math) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			out = mathError(m, fmt.Sprintf("panic: %v", r))
			err = nil
		}
	}()
	out, mathErr := formula.MathML(m.Source, formula.Options{Display: m.Display})
	if mathErr != nil {
		return mathError(m, mathErr.Error()), nil
	}
	return out, nil
}
