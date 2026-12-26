// Command auditcoverage compares the ClickUp V2 and V3 OpenAPI specs against
// the provider implementation using exact (method, normalized path) matching
// for V2 and exact clickupv3 client operation matching for V3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

const (
	defaultTarget      = "all"
	defaultV2SpecPath  = "ClickUp_PUBLIC_API_V2.json"
	defaultV3SpecPath  = "ClickUp_PUBLIC_API_V3.yaml"
	defaultConfigPath  = "generator_config.yml"
	defaultProviderDir = "internal/provider"
)

type options struct {
	target      string
	v2SpecPath  string
	v3SpecPath  string
	configPath  string
	providerDir string
}

type coverageReport struct {
	label       string
	total       int
	implemented int
	missing     map[string][]endpoint
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	var reports []coverageReport
	if opts.target == "v2" || opts.target == "all" {
		rep, err := auditV2(opts, stderr)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		reports = append(reports, rep)
	}
	if opts.target == "v3" || opts.target == "all" {
		rep, err := auditV3(opts)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		reports = append(reports, rep)
	}

	for i, rep := range reports {
		if i > 0 {
			_, _ = fmt.Fprintln(stdout, "---")
			_, _ = fmt.Fprintln(stdout)
		}
		writeReport(stdout, rep)
	}
	return 0
}

func parseFlags(args []string, stderr io.Writer) (options, error) {
	fs := flag.NewFlagSet("auditcoverage", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts options
	fs.StringVar(&opts.target, "target", defaultTarget, "API version to audit: v2, v3, or all")
	fs.StringVar(&opts.v2SpecPath, "v2-spec", defaultV2SpecPath, "path to the ClickUp V2 OpenAPI spec JSON")
	fs.StringVar(&opts.v3SpecPath, "v3-spec", defaultV3SpecPath, "path to the ClickUp V3 OpenAPI spec JSON")
	fs.StringVar(&opts.configPath, "config", defaultConfigPath, "optional path to generator_config.yml")
	fs.StringVar(&opts.providerDir, "provider-dir", defaultProviderDir, "path to internal/provider")
	if err := fs.Parse(args); err != nil {
		return options{}, fmt.Errorf("parse flags: %w", err)
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	opts.target = strings.ToLower(strings.TrimSpace(opts.target))
	if opts.target != "v2" && opts.target != "v3" && opts.target != "all" {
		return options{}, fmt.Errorf("unknown target %q (expected v2, v3, or all)", opts.target)
	}
	return opts, nil
}

func auditV2(opts options, stderr io.Writer) (coverageReport, error) {
	endpoints, err := loadSpecEndpoints(opts.v2SpecPath, true)
	if err != nil {
		return coverageReport{}, err
	}
	implemented, err := collectV2Implemented(opts.providerDir, opts.configPath, stderr)
	if err != nil {
		return coverageReport{}, err
	}
	rep := coverageReport{
		label:   "ClickUp API V2",
		missing: make(map[string][]endpoint),
	}
	for _, ep := range endpoints {
		rep.total++
		key := endpointKey{method: ep.method, path: normalizePath(ep.path)}
		if _, ok := implemented[key]; ok {
			rep.implemented++
			continue
		}
		a := classifyArea(ep.path, ep.operationID)
		rep.missing[a] = append(rep.missing[a], ep)
	}
	return rep, nil
}

func auditV3(opts options) (coverageReport, error) {
	endpoints, err := loadSpecEndpoints(opts.v3SpecPath, false)
	if err != nil {
		return coverageReport{}, err
	}
	calledOps, err := collectV3Operations(opts.providerDir)
	if err != nil {
		return coverageReport{}, err
	}
	rep := coverageReport{
		label:   "ClickUp API V3",
		missing: make(map[string][]endpoint),
	}
	for _, ep := range endpoints {
		rep.total++
		if ep.operationID != "" {
			if _, ok := calledOps[strings.ToLower(ep.operationID)]; ok {
				rep.implemented++
				continue
			}
		}
		a := classifyArea(ep.path, ep.operationID)
		rep.missing[a] = append(rep.missing[a], ep)
	}
	return rep, nil
}

func writeReport(out io.Writer, rep coverageReport) {
	_, _ = fmt.Fprintf(out, "# %s\n", rep.label)
	_, _ = fmt.Fprintf(out, "Total endpoints: %d\n", rep.total)
	_, _ = fmt.Fprintf(out, "Implemented: %d\n", rep.implemented)
	_, _ = fmt.Fprintf(out, "Missing: %d\n\n", rep.total-rep.implemented)

	for _, a := range slices.Sorted(maps.Keys(rep.missing)) {
		eps := rep.missing[a]
		slices.SortFunc(eps, func(x, y endpoint) int {
			if c := strings.Compare(x.method, y.method); c != 0 {
				return c
			}
			return strings.Compare(x.path, y.path)
		})
		_, _ = fmt.Fprintf(out, "## %s (%d missing)\n", a, len(eps))
		for _, ep := range eps {
			_, _ = fmt.Fprintf(out, "  %s %s  [%s]\n", ep.method, ep.path, ep.operationID)
		}
		_, _ = fmt.Fprintln(out)
	}
}
