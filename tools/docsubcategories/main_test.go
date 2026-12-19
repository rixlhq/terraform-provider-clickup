package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRewriteSubcategory(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		content     string
		subcategory string
		want        string
		wantChanged bool
	}{
		{
			name:        "replaces existing subcategory",
			content:     "---\npage_title: \"clickup_task\"\nsubcategory: \"Wrong\"\ndescription: test\n---\n\n# Body\n",
			subcategory: "Tasks",
			want:        "---\npage_title: \"clickup_task\"\nsubcategory: \"Tasks\"\ndescription: test\n---\n\n# Body\n",
			wantChanged: true,
		},
		{
			name:        "inserts missing subcategory",
			content:     "---\npage_title: \"clickup_task\"\n---\n\n# Body\n",
			subcategory: "Tasks",
			want:        "---\npage_title: \"clickup_task\"\nsubcategory: \"Tasks\"\n---\n\n# Body\n",
			wantChanged: true,
		},
		{
			name:        "unchanged when already current",
			content:     "---\nsubcategory: \"Tasks\"\n---\n\n# Body\n",
			subcategory: "Tasks",
			want:        "---\nsubcategory: \"Tasks\"\n---\n\n# Body\n",
			wantChanged: false,
		},
		{
			name:        "no frontmatter left alone",
			content:     "# Body\n",
			subcategory: "Tasks",
			want:        "# Body\n",
			wantChanged: false,
		},
		{
			name:        "unterminated frontmatter left alone",
			content:     "---\nsubcategory: \"Wrong\"\n",
			subcategory: "Tasks",
			want:        "---\nsubcategory: \"Wrong\"\n",
			wantChanged: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, changed := rewriteSubcategory(tt.content, tt.subcategory)
			if got != tt.want || changed != tt.wantChanged {
				t.Fatalf("rewriteSubcategory() = (%q, %v), want (%q, %v)", got, changed, tt.want, tt.wantChanged)
			}
		})
	}
}

func TestSubcategoryMappingCounts(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, group := range subcategoryGroups {
		counts[group.dir] = len(group.mapping)
	}
	if counts[resourcesKind] != 33 {
		t.Errorf("resources mapping has %d entries, want 33", counts[resourcesKind])
	}
	if counts[dataSourcesKind] != 52 {
		t.Errorf("data-sources mapping has %d entries, want 52", counts[dataSourcesKind])
	}
	if len(noImportResources) != 8 {
		t.Errorf("noImportResources has %d entries, want 8", len(noImportResources))
	}
	for resource := range noImportResources {
		if _, ok := subcategoryGroups[0].mapping[resource]; !ok {
			t.Errorf("noImportResources entry %q missing from resources mapping", resource)
		}
	}
}

func TestProcessDocsCheckPassesOnFixture(t *testing.T) {
	t.Parallel()
	root := buildFixture(t)
	var stdout, stderr bytes.Buffer
	if code := processDocs(root, true, &stdout, &stderr); code != 0 {
		t.Fatalf("processDocs(check) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("unexpected output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestProcessDocsRewritesAndReportsUpdatedCount(t *testing.T) {
	t.Parallel()
	root := buildFixture(t)
	path := filepath.Join(root, docsDirName, resourcesKind, "task"+docExtension)
	writeTestFile(t, path, "---\npage_title: \"clickup_task\"\nsubcategory: \"Wrong\"\n---\n\n# Body\n")

	var stdout, stderr bytes.Buffer
	if code := processDocs(root, false, &stdout, &stderr); code != 0 {
		t.Fatalf("processDocs(write) = %d, stderr: %s", code, stderr.String())
	}
	if got, want := stdout.String(), "Updated subcategory frontmatter in 1 doc file(s).\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "subcategory: \"Tasks\"") {
		t.Fatalf("doc was not rewritten: %q", raw)
	}
	stdout.Reset()
	stderr.Reset()
	if code := processDocs(root, true, &stdout, &stderr); code != 0 {
		t.Fatalf("processDocs(check after write) = %d, stderr: %s", code, stderr.String())
	}
}

func TestProcessGroupCheckReportsIssues(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	docsDir := filepath.Join(root, docsDirName, resourcesKind)
	writeTestFile(t, filepath.Join(docsDir, "task.md"), "---\nsubcategory: \"Wrong\"\n---\n\n# Body\n")
	writeTestFile(t, filepath.Join(docsDir, "obsolete.md"), "---\nsubcategory: \"Tasks\"\n---\n\n# Body\n")
	writeTestFile(t, filepath.Join(root, examplesDirName, resourcesKind, "clickup_task", resourceExample), "# resource\n")

	state := &docsRun{root: root, check: true}
	state.processGroup(categoryGroup{
		dir:     resourcesKind,
		mapping: map[string]string{"task": categoryTasks, "space": categorySpaces},
	})
	wantIssues := []string{
		"doc has no subcategory mapping: docs/resources/obsolete.md",
		"subcategory mapping has no doc: docs/resources/space.md",
		"missing import example: " + filepath.Join(root, examplesDirName, resourcesKind, "clickup_task", importExample),
	}
	if got := strings.Join(state.issues, "\n"); got != strings.Join(wantIssues, "\n") {
		t.Fatalf("issues = %q, want %q", got, strings.Join(wantIssues, "\n"))
	}
	if got := strings.Join(state.outOfDate, ","); got != "docs/resources/task.md" {
		t.Fatalf("outOfDate = %q, want docs/resources/task.md", got)
	}
	if state.updated != 0 {
		t.Fatalf("updated = %d, want 0", state.updated)
	}
}

func TestCheckAssociationImports(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, examplesDirName, resourcesKind, "clickup_task_tag", importExample), "# import\n")

	state := &docsRun{root: root}
	state.checkAssociationImports()
	want := "association resource should not have an import example: " + filepath.Join(root, examplesDirName, resourcesKind, "clickup_task_tag", importExample)
	if len(state.issues) != 1 || state.issues[0] != want {
		t.Fatalf("issues = %q, want [%q]", state.issues, want)
	}
}

func TestRunRejectsUnexpectedArguments(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--check", "extra"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run() = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unexpected arguments: extra") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func buildFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, group := range subcategoryGroups {
		docDir := filepath.Join(root, docsDirName, group.dir)
		for name, subcategory := range group.mapping {
			doc := fmt.Sprintf("---\npage_title: \"clickup_%s\"\nsubcategory: \"%s\"\n---\n\n# %s\n", name, subcategory, name)
			writeTestFile(t, filepath.Join(docDir, name+docExtension), doc)
			if group.dir == resourcesKind {
				base := filepath.Join(root, examplesDirName, resourcesKind, "clickup_"+name)
				writeTestFile(t, filepath.Join(base, resourceExample), "# resource\n")
				if _, noImport := noImportResources[name]; !noImport {
					writeTestFile(t, filepath.Join(base, importExample), "# import\n")
				}
			} else {
				base := filepath.Join(root, examplesDirName, dataSourcesKind, "clickup_"+name)
				writeTestFile(t, filepath.Join(base, dataSourceExample), "# data source\n")
			}
		}
	}
	return root
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
