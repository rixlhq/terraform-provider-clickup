// Command genconfig discovers ClickUp OpenAPI endpoints, writes the
// tfplugingen-openapi config, and merges update schemas into create schemas.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

const filePerm = 0o644

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 3 {
		_, _ = fmt.Fprintf(stderr, "usage: genconfig <prepared_spec.json> <output_config.yml> <output_merged.json>\n")
		return 1
	}
	specPath, configPath, mergedPath := args[0], args[1], args[2]

	spec, err := loadSpec(specPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	cfg := discover(spec)

	// Write as JSON because the YAML parser accepts JSON and requires no external YAML dependency.
	if err := writeJSON(configPath, cfg); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", configPath)

	resources, _ := cfg["resources"].(map[string]any)
	for _, name := range slices.Sorted(maps.Keys(resources)) {
		if res, ok := resources[name].(map[string]any); ok {
			mergeUpdateIntoCreate(spec, res)
		}
	}

	if err := writeJSON(mergedPath, spec); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "wrote %s\n", mergedPath)
	return 0
}

func loadSpec(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var spec map[string]any
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return spec, nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", path, err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, filePerm); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
