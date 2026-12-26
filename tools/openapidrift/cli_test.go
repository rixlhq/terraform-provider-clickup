package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunUpdateBaselineAndWriteOutputs(t *testing.T) {
	var gotUA, gotAccept, gotReferer string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		gotReferer = r.Header.Get("Referer")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleBaseline))
	}))
	defer server.Close()

	dir := t.TempDir()
	baselinePath := filepath.Join(dir, "ClickUp_PUBLIC_API_V3.yaml")
	reportPath := filepath.Join(dir, "report.md")
	outputPath := filepath.Join(dir, "github_output.txt")
	t.Setenv(githubOutputEnvVar, outputPath)

	updateCfg := config{target: "v3", specURL: server.URL, baselinePath: baselinePath, updateBaseline: true, timeout: 5 * time.Second}
	if err := run(context.Background(), updateCfg, &strings.Builder{}); err != nil {
		t.Fatalf("update baseline failed: %v", err)
	}
	assertFileContains(t, baselinePath, `"version": "2.0"`)
	if gotUA != browserUserAgent || gotAccept != browserAcceptHeader || gotReferer != clickupSpecReferer {
		t.Fatalf("unexpected request headers: ua=%q accept=%q referer=%q", gotUA, gotAccept, gotReferer)
	}

	checkCfg := config{target: "v3", specURL: server.URL, baselinePath: baselinePath, reportPath: reportPath, writeOutputs: true, timeout: 5 * time.Second}
	if err := run(context.Background(), checkCfg, &strings.Builder{}); err != nil {
		t.Fatalf("drift check failed: %v", err)
	}

	assertFileContains(t, outputPath, "target=v3", "name=ClickUp API v3", "drift=false", "live_version=2.0", "fingerprint=")
	assertFileContains(t, reportPath, "<!-- openapi-drift-report:v3 -->", "No OpenAPI drift detected")
}

func TestRunFailOnDrift(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleDrifted))
	}))
	defer server.Close()

	dir := t.TempDir()
	baselinePath := filepath.Join(dir, "baseline.json")
	if err := os.WriteFile(baselinePath, []byte(sampleBaseline), filePerm); err != nil {
		t.Fatalf("write baseline: %v", err)
	}

	cfg := config{target: "v3", specURL: server.URL, baselinePath: baselinePath, failOnDrift: true, timeout: 5 * time.Second}
	if err := run(context.Background(), cfg, &strings.Builder{}); err == nil {
		t.Fatal("expected error when --fail-on-drift is set and drift is detected")
	}
}

func TestParseFlagsTargetsAndValidation(t *testing.T) {
	t.Parallel()
	cfg, err := parseFlags([]string{"--target", "v3"})
	if err != nil {
		t.Fatalf("parseFlags v3 failed: %v", err)
	}
	if cfg.baselinePath != "ClickUp_PUBLIC_API_V3.yaml" || cfg.displayName != "ClickUp API v3" {
		t.Fatalf("unexpected v3 config: %+v", cfg)
	}

	if _, err := parseFlags([]string{"--target", "v9"}); err == nil {
		t.Fatal("expected error for unknown target")
	}
}

func assertFileContains(t *testing.T, path string, wants ...string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	content := string(raw)
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("expected %s to contain %q, got:\n%s", path, want, content)
		}
	}
}
