package main

import (
	"strings"
	"testing"
)

func TestParentFromResponse(t *testing.T) {
	t.Parallel()
	var lines []string
	appendViewResources(&lines)
	writeResource(&lines, resourceSpec{name: "task", parentFromResponse: parentOverrides["task"]})
	out := strings.Join(lines, "\n")

	for _, want := range []string{
		`parentFromResponse: map[string]string{"team_id": "parent.id"},`,
		`parentFromResponse: map[string]string{"folder_id": "parent.id"},`,
		`parentFromResponse: map[string]string{"list_id": "parent.id"},`,
		`parentFromResponse: map[string]string{"space_id": "parent.id"},`,
		`parentFromResponse: map[string]string{"list_id": "list.id"},`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated resources miss %s", want)
		}
	}
}
