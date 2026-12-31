//go:build nomath

package preview

import gomdgo "github.com/polestorm/gomdgo/markdown"

const mathLibrary = ""

// addMath does nothing with the nomath tag: a dollar sign is ordinary text and a math block is a code block.
func addMath(*gomdgo.Config) {}
