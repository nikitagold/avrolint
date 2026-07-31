// Command avrolint lints Avro schema (.avsc) files for quality and style.
//
// Usage:
//
//	avrolint [flags] <path>...
//	avrolint custom            # build a binary with third-party rule plugins
//
// Exit status is 0 when no error-severity violations are found, and 1 otherwise —
// including config, parse, and I/O failures. Run `avrolint -h` for flags.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/nikitagold/avrolint/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		// ErrViolationsFound means the report was already printed; just exit 1.
		if !errors.Is(err, cmd.ErrViolationsFound) {
			fmt.Fprintln(os.Stderr, "avrolint:", err)
		}
		os.Exit(1)
	}
}
