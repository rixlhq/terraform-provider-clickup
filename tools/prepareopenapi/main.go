// Command prepareopenapi flattens unsupported OpenAPI schema composition
// for terraform-plugin-codegen-openapi.
package main

import (
	"fmt"
	"io"
	"os"
)

const filePerm = 0o644

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		_, _ = fmt.Fprintf(stderr, "usage: prepareopenapi <input.json> <output.json>\n")
		return 1
	}
	inputPath, outputPath := args[0], args[1]

	raw, err := os.ReadFile(inputPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: read %s: %v\n", inputPath, err)
		return 1
	}
	propOrders := recordPropOrders(raw)

	spec, err := decodeSpec(raw, inputPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	prepared := prepare(spec)

	out, err := marshalSpecOrdered(prepared, propOrders)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: marshal output: %v\n", err)
		return 1
	}
	if err := os.WriteFile(outputPath, out, filePerm); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: write %s: %v\n", outputPath, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", outputPath)
	return 0
}
