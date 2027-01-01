package provider_test

import (
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

type driftCase struct {
	name     string
	resource string
	// response of the parent GET after apply; status 0 means 200.
	status  int
	body    string
	drifted bool
}

const (
	tagConfig      = "resource \"clickup_task_tag\" \"a\" {\n task_id = \"t1\"\n tag_name = \"Urgent\"\n}"
	linkConfig     = "resource \"clickup_task_link\" \"a\" {\n task_id = \"t1\"\n links_to = \"t2\"\n}"
	dependsConfig  = "resource \"clickup_task_dependency\" \"a\" {\n task_id = \"t1\"\n depends_on_id = \"t2\"\n}"
	blocksConfig   = "resource \"clickup_task_dependency\" \"a\" {\n task_id = \"t1\"\n dependency_of = \"t2\"\n}"
	listTaskConfig = "resource \"clickup_list_task\" \"a\" {\n list_id = \"l1\"\n task_id = \"t1\"\n}"
	fieldConfig    = "resource \"clickup_task_custom_field\" \"a\" {\n task_id = \"t1\"\n field_id = \"cf1\"\n value = \"x\"\n}"
	taskGuest      = "resource \"clickup_task_guest\" \"a\" {\n task_id = \"t1\"\n guest_id = \"g1\"\n permission_level = \"read\"\n}"
	folderGuest    = "resource \"clickup_folder_guest\" \"a\" {\n folder_id = \"f1\"\n guest_id = \"g1\"\n permission_level = \"read\"\n}"
	listGuest      = "resource \"clickup_list_guest\" \"a\" {\n list_id = \"l1\"\n guest_id = \"g1\"\n permission_level = \"read\"\n}"
)

// driftBodies holds, per association, the parent object with it in place.
var driftBodies = map[string]string{
	tagConfig:      `{"id":"t1","tags":[{"name":"urgent"}]}`,
	linkConfig:     `{"id":"t1","linked_tasks":[{"task_id":"t2","link_id":"t1"}]}`,
	dependsConfig:  `{"id":"t1","dependencies":[{"task_id":"t1","depends_on":"t2"}]}`,
	blocksConfig:   `{"id":"t1","dependencies":[{"task_id":"t2","depends_on":"t1"}]}`,
	listTaskConfig: `{"id":"t1","list":{"id":"home"},"locations":[{"id":"l1"}]}`,
	fieldConfig:    `{"id":"t1","custom_fields":[{"id":"cf1","value":"other representation"}]}`,
	taskGuest:      `{"id":"t1"}`,
	folderGuest:    `{"id":"f1"}`,
	listGuest:      `{"id":"l1"}`,
}

var driftCases = []driftCase{
	{name: "tag kept, case-insensitive", resource: tagConfig, body: driftBodies[tagConfig]},
	{name: "tag removed", resource: tagConfig, body: `{"id":"t1","tags":[]}`, drifted: true},
	{name: "tag key absent", resource: tagConfig, body: `{"id":"t1"}`},
	{name: "tag unexpected shape", resource: tagConfig, body: `{"id":"t1","tags":["urgent"]}`},
	{name: "tag task gone", resource: tagConfig, status: http.StatusNotFound, drifted: true},
	{name: "link kept, reversed", resource: linkConfig, body: driftBodies[linkConfig]},
	{name: "link removed", resource: linkConfig, body: `{"id":"t1","linked_tasks":[]}`, drifted: true},
	{name: "link unexpected shape", resource: linkConfig, body: `{"id":"t1","linked_tasks":[{}]}`},
	{name: "depends_on kept", resource: dependsConfig, body: driftBodies[dependsConfig]},
	{name: "depends_on reversed is drift", resource: dependsConfig, body: driftBodies[blocksConfig], drifted: true},
	{name: "dependency_of kept", resource: blocksConfig, body: driftBodies[blocksConfig]},
	{name: "dependency_of removed", resource: blocksConfig, body: `{"id":"t1","dependencies":[]}`, drifted: true},
	{name: "dependencies null", resource: blocksConfig, body: `{"id":"t1","dependencies":null}`},
	{name: "location kept", resource: listTaskConfig, body: driftBodies[listTaskConfig]},
	{name: "home list", resource: listTaskConfig, body: `{"id":"t1","list":{"id":"l1"}}`},
	{name: "location removed", resource: listTaskConfig, body: `{"id":"t1","list":{"id":"home"},"locations":[]}`, drifted: true},
	{name: "locations absent", resource: listTaskConfig, body: `{"id":"t1","list":{"id":"home"}}`},
	{name: "field value not compared", resource: fieldConfig, body: driftBodies[fieldConfig]},
	{name: "field without value", resource: fieldConfig, body: `{"id":"t1","custom_fields":[{"id":"cf1"}]}`, drifted: true},
	{name: "field gone", resource: fieldConfig, body: `{"id":"t1","custom_fields":[]}`, drifted: true},
	{name: "fields absent", resource: fieldConfig, body: `{"id":"t1"}`},
	{name: "task guest parent gone", resource: taskGuest, status: http.StatusNotFound, drifted: true},
	{name: "folder guest parent gone", resource: folderGuest, status: http.StatusNotFound, drifted: true},
	{name: "list guest parent gone", resource: listGuest, status: http.StatusNotFound, drifted: true},
	{name: "list guest parent present", resource: listGuest, body: driftBodies[listGuest]},
}

func TestAccAssociationDrift(t *testing.T) {
	for _, tc := range driftCases {
		t.Run(tc.name, func(t *testing.T) { runDriftCase(t, tc) })
	}
}

// runDriftCase applies with the association in place, then plans against tc's response.
func runDriftCase(t *testing.T, tc driftCase) {
	t.Helper()
	var changed atomic.Bool
	m := newRequestLog(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method != http.MethodGet:
			_, _ = w.Write([]byte(`{}`))
		case !changed.Load():
			_, _ = w.Write([]byte(driftBodies[tc.resource]))
		default:
			if tc.status != 0 {
				w.WriteHeader(tc.status)
			}
			_, _ = w.Write([]byte(tc.body))
		}
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: m.config(tc.resource)},
			{
				PreConfig:          func() { changed.Store(true) },
				Config:             m.config(tc.resource),
				PlanOnly:           true,
				ExpectNonEmptyPlan: tc.drifted,
			},
		},
	})
}
