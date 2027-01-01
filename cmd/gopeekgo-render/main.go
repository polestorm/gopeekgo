// Command gopeekgo-render writes to standard output exactly the HTML page that the gopeekgo Quick Look
// extension returns for a file (preview.File): Markdown with Mermaid diagrams as SVG and highlighted code
// blocks, a .mmd or .mermaid file as one diagram, or a source file as highlighted code, in one self-contained
// page; a Markdown file embeds the images next to it. Standard input is read as Markdown, with images left as addresses. It is used to look at the result outside Finder and
// to measure it (docs/benchmark.md).
//
// Usage:
//
//	gopeekgo-render file.md > page.html
//	gopeekgo-render < file.md > page.html
//	gopeekgo-render -version
//
// Building with -tags nohighlight leaves syntax highlighting out, as for the extension.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/polestorm/gopeekgo/preview"
)

func main() {
	version := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gopeekgo-render [-version] [file]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *version {
		fmt.Println("gopeekgo-render", preview.Version)
		return
	}
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	var page []byte
	if flag.NArg() == 1 {
		src, err := os.ReadFile(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gopeekgo-render:", err)
			os.Exit(1)
		}
		page = preview.FileAt(src, flag.Arg(0))
	} else {
		src, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gopeekgo-render:", err)
			os.Exit(1)
		}
		page = preview.File(src, "stdin")
	}
	if _, err := os.Stdout.Write(page); err != nil {
		fmt.Fprintln(os.Stderr, "gopeekgo-render:", err)
		os.Exit(1)
	}
}
