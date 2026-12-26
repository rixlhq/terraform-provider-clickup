// Command openapidrift checks the live ClickUp OpenAPI specifications against the committed repository baselines.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type targetSpec struct {
	name         string
	displayName  string
	specURL      string
	baselinePath string
}

type config struct {
	target         string
	displayName    string
	specURL        string
	baselinePath   string
	reportPath     string
	updateBaseline bool
	writeOutputs   bool
	failOnDrift    bool
	timeout        time.Duration
}

const (
	defaultTarget       = "v2"
	defaultTimeout      = 30 * time.Second
	specURLEnvVar       = "OPENAPI_SPEC_URL"
	githubOutputEnvVar  = "GITHUB_OUTPUT"
	maxSpecBytes        = 16 << 20
	filePerm            = 0o644
	dirPerm             = 0o755
	browserUserAgent    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"
	browserAcceptHeader = "application/json,*/*"
	clickupSpecReferer  = "https://developer.clickup.com/docs/open-api-spec"
)

var (
	errEmptyGitHubOutput = errors.New("--write-outputs requires GITHUB_OUTPUT environment variable to be set")

	knownTargets = map[string]targetSpec{
		"v2": {
			name:         "v2",
			displayName:  "ClickUp API v2",
			specURL:      "https://developer.clickup.com/openapi/clickup-api-v2-reference.json",
			baselinePath: "ClickUp_PUBLIC_API_V2.json",
		},
		"v3": {
			name:         "v3",
			displayName:  "ClickUp API v3",
			specURL:      "https://developer.clickup.com/openapi/ClickUp_PUBLIC_API_V3.yaml",
			baselinePath: "ClickUp_PUBLIC_API_V3.yaml",
		},
	}
)

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := run(context.Background(), cfg, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags(args []string) (config, error) {
	fs := flag.NewFlagSet("openapidrift", flag.ContinueOnError)
	var cfg config
	fs.StringVar(&cfg.target, "target", defaultTarget, "target ClickUp API spec to check (v2 or v3)")
	fs.StringVar(&cfg.displayName, "name", "", "display name for reports (defaults to the target name)")
	fs.StringVar(&cfg.specURL, "spec-url", "", "URL of the live OpenAPI JSON specification (overrides target default and OPENAPI_SPEC_URL)")
	fs.StringVar(&cfg.baselinePath, "baseline", "", "path to the committed baseline OpenAPI JSON file (overrides target default)")
	fs.StringVar(&cfg.reportPath, "report", "", "optional path to write the Markdown drift report")
	fs.BoolVar(&cfg.updateBaseline, "update-baseline", false, "fetch the live spec, canonicalize it, and write it to --baseline")
	fs.BoolVar(&cfg.writeOutputs, "write-outputs", false, "append drift outputs to GITHUB_OUTPUT")
	fs.BoolVar(&cfg.failOnDrift, "fail-on-drift", false, "exit with a non-zero status code when drift is detected")
	fs.DurationVar(&cfg.timeout, "timeout", defaultTimeout, "HTTP request timeout when fetching --spec-url")
	if err := fs.Parse(args); err != nil {
		return config{}, fmt.Errorf("parse flags: %w", err)
	}
	return resolveConfig(cfg)
}

func resolveConfig(cfg config) (config, error) {
	cfg.target = strings.ToLower(strings.TrimSpace(cfg.target))
	if cfg.target == "" {
		cfg.target = defaultTarget
	}
	spec, ok := knownTargets[cfg.target]
	if !ok {
		return config{}, fmt.Errorf("unknown target %q (expected v2 or v3)", cfg.target)
	}
	if cfg.displayName == "" {
		cfg.displayName = spec.displayName
	}
	if cfg.specURL == "" {
		if envURL := strings.TrimSpace(os.Getenv(specURLEnvVar)); envURL != "" {
			cfg.specURL = envURL
		} else {
			cfg.specURL = spec.specURL
		}
	}
	if cfg.baselinePath == "" {
		cfg.baselinePath = spec.baselinePath
	}
	return cfg, nil
}

func run(ctx context.Context, cfg config, out io.Writer) error {
	resolved, err := resolveConfig(cfg)
	if err != nil {
		return err
	}

	liveRaw, err := fetchSpec(ctx, resolved.specURL, resolved.timeout)
	if err != nil {
		return err
	}

	if resolved.updateBaseline {
		return updateBaseline(resolved.baselinePath, liveRaw, out)
	}

	baselineRaw, err := os.ReadFile(resolved.baselinePath)
	if err != nil {
		return fmt.Errorf("read baseline %s: %w", resolved.baselinePath, err)
	}

	report, err := diffSpecs(baselineRaw, liveRaw)
	if err != nil {
		return err
	}
	report.Target = resolved.target
	report.DisplayName = resolved.displayName

	if err := writeOutputsAndReport(resolved, report); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(out, summaryLine(report)); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	if resolved.failOnDrift && report.HasDrift {
		return fmt.Errorf("%s openapi drift detected (live version %s)", resolved.displayName, displayVersion(report.LiveVersion))
	}
	return nil
}

func updateBaseline(path string, liveRaw []byte, out io.Writer) error {
	normalized, version, err := normalizeSpecForBaseline(liveRaw)
	if err != nil {
		return fmt.Errorf("normalize live spec: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("create baseline directory: %w", err)
	}
	if err := os.WriteFile(path, normalized, filePerm); err != nil {
		return fmt.Errorf("write baseline %s: %w", path, err)
	}
	if _, err := fmt.Fprintf(out, "Updated normalized baseline %s from live version %s\n", path, displayVersion(version)); err != nil {
		return fmt.Errorf("write status: %w", err)
	}
	return nil
}

func writeOutputsAndReport(cfg config, report DriftReport) error {
	if cfg.reportPath != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.reportPath), dirPerm); err != nil {
			return fmt.Errorf("create report directory: %w", err)
		}
		if err := os.WriteFile(cfg.reportPath, []byte(renderMarkdown(report)), filePerm); err != nil {
			return fmt.Errorf("write report %s: %w", cfg.reportPath, err)
		}
	}
	if cfg.writeOutputs {
		path := strings.TrimSpace(os.Getenv(githubOutputEnvVar))
		if path == "" {
			return errEmptyGitHubOutput
		}
		if err := appendGitHubOutputs(path, report); err != nil {
			return err
		}
	}
	return nil
}

func appendGitHubOutputs(path string, report DriftReport) error {
	var b strings.Builder
	fmt.Fprintf(&b, "target=%s\n", sanitizeOutputValue(report.Target))
	fmt.Fprintf(&b, "name=%s\n", sanitizeOutputValue(report.DisplayName))
	fmt.Fprintf(&b, "drift=%t\n", report.HasDrift)
	fmt.Fprintf(&b, "live_version=%s\n", sanitizeOutputValue(report.LiveVersion))
	fmt.Fprintf(&b, "baseline_version=%s\n", sanitizeOutputValue(report.BaselineVersion))
	fmt.Fprintf(&b, "summary=%s\n", sanitizeOutputValue(summaryLine(report)))
	fmt.Fprintf(&b, "fingerprint=%s\n", reportFingerprint(report))

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func sanitizeOutputValue(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "\r", " "), "\n", " ")
}

func reportFingerprint(report DriftReport) string {
	sum := sha256.Sum256([]byte(report.normalizedBase + "\n" + report.normalizedLive))
	return hex.EncodeToString(sum[:])[:12]
}

func fetchSpec(ctx context.Context, url string, timeout time.Duration) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	// developer.clickup.com (ReadMe.io) serves a JS bot-check page to default clients.
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", browserAcceptHeader)
	req.Header.Set("Referer", clickupSpecReferer)

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch openapi spec: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "warn: close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s fetching openapi spec", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSpecBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read openapi spec: %w", err)
	}
	if len(body) > maxSpecBytes {
		return nil, fmt.Errorf("openapi spec exceeds %d byte limit", maxSpecBytes)
	}
	return body, nil
}
