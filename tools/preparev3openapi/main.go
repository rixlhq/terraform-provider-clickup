// Command preparev3openapi rewrites ID path parameters typed as "number" in the
// V3 spec to int64, so ogen does not format them as floats ("123.0000000000").
// The committed spec stays pristine as the drift baseline.
package main

import (
	"fmt"
	"io"
	"os"
)

const filePerm = 0o644

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if len(args) != 2 {
		_, _ = fmt.Fprintln(stderr, "usage: preparev3openapi <input> <output>")
		return 1
	}
	if err := prepareFile(args[0], args[1]); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func prepareFile(input, output string) error {
	raw, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	prepared, err := prepare(raw)
	if err != nil {
		return fmt.Errorf("prepare %s: %w", input, err)
	}
	return os.WriteFile(output, prepared, filePerm)
}
