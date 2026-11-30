// Command quote reads one order per line as JSON on stdin and writes one quote
// per line on stdout. The data folder is the first argument (run.sh resolves it).
//
// Phase 0 skeleton: the engine is not written yet, so it reads its input and
// prints nothing. The worked examples are expected to fail until Phase 4.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: quote <data-folder>")
		os.Exit(2)
	}
	if _, err := io.Copy(io.Discard, bufio.NewReader(os.Stdin)); err != nil {
		fmt.Fprintln(os.Stderr, "quote:", err)
		os.Exit(1)
	}
}
