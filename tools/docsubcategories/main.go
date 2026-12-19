// Command docsubcategories applies and validates Terraform Registry subcategory
// frontmatter on generated docs and checks documentation examples.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	docsDirName       = "docs"
	examplesDirName   = "examples"
	resourcesKind     = "resources"
	dataSourcesKind   = "data-sources"
	docExtension      = ".md"
	frontmatterDelim  = "---\n"
	resourceExample   = "resource.tf"
	dataSourceExample = "data-source.tf"
	importExample     = "import.sh"
)

var subcategoryRE = regexp.MustCompile(`(?m)^subcategory:\s*".*"$`)

type docsRun struct {
	root      string
	check     bool
	issues    []string
	outOfDate []string
	updated   int
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docsubcategories", flag.ContinueOnError)
	flags.SetOutput(stderr)
	check := flags.Bool("check", false, "verify docs and examples without writing files")
	root := flags.String("root", ".", "provider repository root")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	return processDocs(*root, *check, stdout, stderr)
}

func processDocs(root string, check bool, stdout, stderr io.Writer) int {
	state := &docsRun{root: root, check: check}
	for _, group := range subcategoryGroups {
		state.processGroup(group)
	}
	state.checkAssociationImports()
	if len(state.outOfDate) > 0 {
		state.issues = append(state.issues, "docs with outdated subcategory frontmatter: "+strings.Join(state.outOfDate, ", "))
	}
	for _, issue := range state.issues {
		_, _ = fmt.Fprintf(stderr, "error: %s\n", issue)
	}
	if !check {
		_, _ = fmt.Fprintf(stdout, "Updated subcategory frontmatter in %d doc file(s).\n", state.updated)
	}
	if len(state.issues) > 0 {
		return 1
	}
	return 0
}

func (r *docsRun) processGroup(group categoryGroup) {
	docsDir := filepath.Join(r.root, docsDirName, group.dir)
	info, err := os.Stat(docsDir)
	if err != nil || !info.IsDir() {
		r.issues = append(r.issues, "missing docs directory: "+docsDir)
		return
	}
	existing := existingDocs(docsDir)
	for _, name := range slices.Sorted(maps.Keys(existing)) {
		if _, ok := group.mapping[name]; !ok {
			r.issues = append(r.issues, fmt.Sprintf("doc has no subcategory mapping: docs/%s/%s%s", group.dir, name, docExtension))
		}
	}
	names := slices.Sorted(maps.Keys(group.mapping))
	for _, name := range names {
		if _, ok := existing[name]; !ok {
			r.issues = append(r.issues, fmt.Sprintf("subcategory mapping has no doc: docs/%s/%s%s", group.dir, name, docExtension))
		}
	}
	for _, name := range names {
		r.processDoc(group.dir, name, group.mapping[name])
	}
}

func (r *docsRun) processDoc(kind, name, subcategory string) {
	path := filepath.Join(r.root, docsDirName, kind, name+docExtension)
	if !isFile(path) {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		r.issues = append(r.issues, fmt.Sprintf("failed to read docs/%s/%s%s: %v", kind, name, docExtension, err))
		return
	}
	updatedText, changed := rewriteSubcategory(string(raw), subcategory)
	if changed {
		if r.check {
			r.outOfDate = append(r.outOfDate, fmt.Sprintf("docs/%s/%s%s", kind, name, docExtension))
		} else if err := os.WriteFile(path, []byte(updatedText), 0o644); err != nil {
			r.issues = append(r.issues, fmt.Sprintf("failed to write docs/%s/%s%s: %v", kind, name, docExtension, err))
		} else {
			r.updated++
		}
	}
	r.checkExamples(kind, name)
}

func (r *docsRun) checkExamples(kind, name string) {
	if kind == resourcesKind {
		base := filepath.Join(r.root, examplesDirName, resourcesKind, "clickup_"+name)
		example := filepath.Join(base, resourceExample)
		if !isFile(example) {
			r.issues = append(r.issues, "missing example: "+example)
		}
		importSh := filepath.Join(base, importExample)
		if _, noImport := noImportResources[name]; !noImport && !isFile(importSh) {
			r.issues = append(r.issues, "missing import example: "+importSh)
		}
		return
	}
	example := filepath.Join(r.root, examplesDirName, dataSourcesKind, "clickup_"+name, dataSourceExample)
	if !isFile(example) {
		r.issues = append(r.issues, "missing example: "+example)
	}
}

func (r *docsRun) checkAssociationImports() {
	for _, resource := range slices.Sorted(maps.Keys(noImportResources)) {
		importSh := filepath.Join(r.root, examplesDirName, resourcesKind, "clickup_"+resource, importExample)
		if exists(importSh) {
			r.issues = append(r.issues, "association resource should not have an import example: "+importSh)
		}
	}
}

func rewriteSubcategory(content, subcategory string) (string, bool) {
	desired := fmt.Sprintf(`subcategory: "%s"`, subcategory)
	if !strings.HasPrefix(content, frontmatterDelim) {
		return content, false
	}
	parts := strings.SplitN(content, frontmatterDelim, 3)
	if len(parts) < 3 {
		return content, false
	}
	frontmatter, body := parts[1], parts[2]
	var newFrontmatter string
	if loc := subcategoryRE.FindStringIndex(frontmatter); loc != nil {
		newFrontmatter = frontmatter[:loc[0]] + desired + frontmatter[loc[1]:]
	} else {
		newFrontmatter = strings.TrimRight(frontmatter, "\n") + "\n" + desired + "\n"
	}
	updated := frontmatterDelim + newFrontmatter + frontmatterDelim + body
	return updated, updated != content
}

func existingDocs(dir string) map[string]struct{} {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return map[string]struct{}{}
	}
	names := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), docExtension) {
			continue
		}
		names[strings.TrimSuffix(entry.Name(), docExtension)] = struct{}{}
	}
	return names
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
