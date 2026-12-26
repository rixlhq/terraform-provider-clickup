// Command genprovider generates internal/provider/datasources.go and
// internal/provider/resources.go from generator_config.yml and the prepared
// OpenAPI specification.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	filePerm     = 0o644
	generatedDir = "internal/provider/generated"
	dsOutPath    = "internal/provider/datasources.go"
	resOutPath   = "internal/provider/resources.go"
)

var pathParamRE = regexp.MustCompile(`\{(\w+)\}`)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		_, _ = fmt.Fprintf(stderr, "usage: genprovider <generator_config.yml> <prepared_spec.json>\n")
		return 1
	}
	cfg, err := loadJSONObject(args[0])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	specRaw, err := os.ReadFile(args[1])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: read %s: %v\n", args[1], err)
		return 1
	}
	spec, err := decodeSpecOrdered(specRaw)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: decode %s: %v\n", args[1], err)
		return 1
	}

	if err := os.WriteFile(dsOutPath, []byte(emitDataSources(cfg, generatedDir, stderr)), filePerm); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: write %s: %v\n", dsOutPath, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", dsOutPath)

	resContent, err := emitResources(cfg, spec, generatedDir, stderr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := os.WriteFile(resOutPath, []byte(resContent), filePerm); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: write %s: %v\n", resOutPath, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", resOutPath)
	return 0
}

func loadJSONObject(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out map[string]any
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return out, nil
}

func normalizePathParams(path string) string {
	return pathParamRE.ReplaceAllStringFunc(path, strings.ToLower)
}

func snakeToPascal(name string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(strings.ToLower(part[1:]))
	}
	return b.String()
}

func snakeToCamel(name string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(part[1:])
	}
	return b.String()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func genPkgExists(genDir, pkg string) bool {
	return dirExists(filepath.Join(genDir, pkg))
}
