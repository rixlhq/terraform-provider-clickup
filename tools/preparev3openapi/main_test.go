package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleSpec = `{
  "components": {"schemas": {
    "WorkspaceIDPath": {"type": "number"},
    "SharedID": {"type": "number"},
    "Event": {"type": "object", "properties": {"id": {"$ref": "#/components/schemas/SharedID"}}}
  }},
  "paths": {"/w/{workspace_id}/a/{list_id}/{page_id}/{ratio}": {
    "parameters": [{"in": "path", "name": "list_id", "schema": {"type": "number"}}],
    "get": {"parameters": [
      {"in": "path", "name": "workspace_id", "schema": {"$ref": "#/components/schemas/WorkspaceIDPath"}},
      {"in": "path", "name": "page_id", "schema": {"$ref": "#/components/schemas/SharedID"}},
      {"in": "path", "name": "ratio", "schema": {"type": "number"}},
      {"in": "query", "name": "user_id", "schema": {"type": "number"}}
    ]}
  }}
}`

func TestPrepareRewritesOnlyPathIDs(t *testing.T) {
	t.Parallel()
	got, err := prepare([]byte(sampleSpec))
	if err != nil {
		t.Fatal(err)
	}
	const integer = `{"type": "integer", "format": "int64"}`
	want := strings.Replace(sampleSpec, `"WorkspaceIDPath": {"type": "number"}`, `"WorkspaceIDPath": `+integer, 1)
	want = strings.Replace(want, `"name": "list_id", "schema": {"type": "number"}`, `"name": "list_id", "schema": `+integer, 1)
	// Byte-for-byte otherwise, so ogen keeps the property order.
	if string(got) != want {
		t.Fatalf("prepared spec:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunWritesPreparedFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.json"), filepath.Join(dir, "out.json")
	if err := os.WriteFile(in, []byte(sampleSpec), filePerm); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{in, out}, io.Discard); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if data, err := os.ReadFile(out); err != nil || !strings.Contains(string(data), `"int64"`) {
		t.Fatalf("output: %s, %v", data, err)
	}
	if code := run(nil, io.Discard); code == 0 {
		t.Fatal("expected a usage error")
	}
}
