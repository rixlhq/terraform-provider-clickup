package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccImport_comments(t *testing.T) {
	comments := `{"comments":[{"id":"5","comment_text":"E","date":"1","resolved":false,"assignee":{"id":7}}]}`
	attrs := func(parent string) string { return parent + " = \"p\"\ncomment_text = \"E\"" }
	comment := func(typ, parent, path string) importCase {
		return importCase{typ: typ, id: "p:5", attrs: attrs(parent), gets: map[string]string{path: comments}}
	}
	reply := comment("comment_reply", "parent_comment_id", "/v2/comment/p/reply")
	reply.gets = map[string]string{"/v2/comment/p/reply": `{"comments":[{"id":"5","comment_text":"E","resolved":false}]}`}

	runImportCases(t, map[string]importCase{
		"task_comment":  comment("task_comment", "task_id", "/v2/task/p/comment"),
		"list_comment":  comment("list_comment", "list_id", "/v2/list/p/comment"),
		"view_comment":  comment("view_comment", "view_id", "/v2/view/p/comment"),
		"comment_reply": reply,
	})
}

func TestAccImport_taskChildren(t *testing.T) {
	checklistAttrs := "task_id = \"abc\"\nname = \"E\""
	checklist := map[string]string{"/v2/task/abc": `{"id":"abc","checklists":[{"id":"5","name":"E"}]}`}

	runImportCases(t, map[string]importCase{
		"task_checklist": {typ: "task_checklist", id: "abc:5", attrs: checklistAttrs, gets: checklist},
		"task_checklist bare id": {
			typ: "task_checklist", id: "5", attrs: checklistAttrs, gets: checklist, wantErr: `expected\s+task_id:checklist_id`,
		},
		// ClickUp has no checklist item read, so the configuration is applied in place.
		"checklist_item": {
			typ: "checklist_item", id: "c1:5", attrs: "checklist_id = \"c1\"\nname = \"E\"", action: plancheck.ResourceActionUpdate,
			gets: map[string]string{"/v2/checklist/c1/checklist_item/5": `{}`},
		},
		"task_time": {
			typ: "task_time", id: "abc:5", attrs: "task_id = \"abc\"\nstart = 1\nend = 2\ntime = 1",
			gets: map[string]string{"/v2/task/abc/time": `{"data":[{"intervals":[{"id":"5","start":"1","end":"2","time":"1"}]}]}`},
		},
	})
}

func TestAccImport_goalsAndTime(t *testing.T) {
	keyResult := `{"goal":{"id":"g1","key_results":[{"id":"k1","name":"E","type":"number","unit":"km",
"owners":[{"id":1,"username":"u"}],"steps_start":0,"steps_end":10,"steps_current":0,"task_ids":[],"list_ids":[]}]}}`

	runImportCases(t, map[string]importCase{
		"goal": {
			typ: "goal", id: "g1",
			attrs: "team_id = \"9\"\nname = \"E\"\ndescription = \"d\"\ncolor = \"#fff\"\ndue_date = 1\nmultiple_owners = true\nowners = [1]",
			gets:  map[string]string{"/v2/goal/g1": `{"goal":{"id":"g1","name":"E","team_id":"9","description":"d","color":"#fff","due_date":"1","multiple_owners":true,"owners":[{"id":1}]}}`},
		},
		"key_result": {
			typ: "key_result", id: "g1:k1",
			attrs: "goal_id = \"g1\"\nname = \"E\"\ntype = \"number\"\nunit = \"km\"\nowners = [1]\nsteps_start = 0\nsteps_end = 10",
			gets:  map[string]string{"/v2/goal/g1": keyResult},
		},
		// The time entry read response is not mapped, so values are applied in place.
		"time_entry": {
			typ: "time_entry", id: "9:t1", attrs: "team_id = \"9\"\nstart = 1\nduration = 1", action: plancheck.ResourceActionUpdate,
			gets: map[string]string{"/v2/team/9/time_entries/t1": `{"data":{"id":"t1","start":"1","duration":"1"}}`},
		},
	})
}

func TestAccImport_workspaceObjects(t *testing.T) {
	group := map[string]string{"/v2/group": `{"groups":[{"id":"4","name":"E","team_id":"9","members":[{"id":1}]}]}`}
	groupAttrs := "team_id = \"9\"\nname = \"E\"\nmembers = { add = [1] }"

	runImportCases(t, map[string]importCase{
		"user_group":         {typ: "user_group", id: "9:4", attrs: groupAttrs, gets: group},
		"user_group bare id": {typ: "user_group", id: "4", attrs: groupAttrs, gets: group, wantErr: `expected\s+team_id:group_id`},
		"space_tag": {
			typ: "space_tag", id: "3:urgent", attrs: "space_id = \"3\"\ntag = { name = \"urgent\", tag_fg = \"#fff\", tag_bg = \"#000\" }",
			gets: map[string]string{"/v2/space/3/tag": `{"tags":[{"name":"urgent","tag_fg":"#fff","tag_bg":"#000"}]}`},
		},
		"webhook": {
			typ: "webhook", id: "9:wh1", attrs: "team_id = 9\nendpoint = \"https://example.com/h\"\nevents = [\"taskCreated\"]",
			gets: map[string]string{"/v2/team/9/webhook": `{"webhooks":[{"id":"wh1","endpoint":"https://example.com/h","events":["taskCreated"],"team_id":9,"status":"active"}]}`},
		},
		"chat_channel": {
			typ: "chat_channel", id: "9:ch1", attrs: "workspace_id = \"9\"\nname = \"E\"",
			gets: map[string]string{"/api/v3/workspaces/9/chat/channels/ch1": `{"data":{"id":"ch1","name":"E","visibility":"PUBLIC","type":"CHANNEL","parent":{"id":"","type":0},"creator":"u1","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","workspace_id":"9","archived":false,"links":{"members":"","followers":""}}}`},
		},
		"team_user": {
			typ: "team_user", id: "9:7", attrs: "team_id = \"9\"\nemail = \"a@example.com\"\nadmin = false",
			gets: map[string]string{"/v2/team/9/user/7": `{"member":{"user":{"id":7,"email":"a@example.com","role":3}}}`},
		},
		"team_guest": {
			typ: "team_guest", id: "9:7", attrs: "team_id = \"9\"\nemail = \"a@example.com\"",
			gets: map[string]string{"/v2/team/9/guest/7": `{"guest":{"user":{"id":7,"email":"a@example.com"}}}`},
		},
	})
}
