package provider_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// requestLog is a mock ClickUp server recording "METHOD raw-request-URI".
// The raw URI is needed because r.URL.Path is already percent-decoded.
type requestLog struct {
	*httptest.Server

	mu   sync.Mutex
	seen []string
}

func newRequestLog(t *testing.T, handler http.HandlerFunc) *requestLog {
	t.Helper()
	l := &requestLog{}
	l.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.seen = append(l.seen, r.Method+" "+r.URL.RequestURI())
		handler(w, r)
	}))
	t.Cleanup(l.Close)
	return l
}

func (l *requestLog) assertSeen(t *testing.T, want ...string) {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, w := range want {
		if !slices.Contains(l.seen, w) {
			t.Errorf("request %q not seen in %q", w, l.seen)
		}
	}
}

func (l *requestLog) config(body string) string {
	return `provider "clickup" {
  base_url  = "` + l.URL + `"
  api_token = "pk_test"
}
` + body
}

func TestAccAssociationPathEscaping(t *testing.T) {
	m := newRequestLog(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{Config: m.config(`
resource "clickup_task_tag" "hash" {
  task_id  = "abc"
  tag_name = "c#"
}
resource "clickup_task_tag" "slash" {
  task_id  = "abc"
  tag_name = "ui/ux"
}
`)}},
	})

	m.assertSeen(t,
		"POST /v2/task/abc/tag/c%23", "DELETE /v2/task/abc/tag/c%23",
		"POST /v2/task/abc/tag/ui%2Fux", "DELETE /v2/task/abc/tag/ui%2Fux",
	)
}

// IDs are user-supplied on import, so team member paths must escape them too.
func TestAccTeamMemberPathEscaping(t *testing.T) {
	m := newRequestLog(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"member":{"user":{"id":0}},"guest":{"user":{"id":0}}}`))
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             m.config("resource \"clickup_team_user\" \"a\" {\n team_id = \"t/1\"\n email = \"a@b.c\"\n}"),
				ResourceName:       "clickup_team_user.a",
				ImportState:        true,
				ImportStateId:      "t/1:u#2",
				ImportStatePersist: false,
			},
			{
				Config:             m.config("resource \"clickup_team_guest\" \"a\" {\n team_id = \"t/1\"\n email = \"a@b.c\"\n}"),
				ResourceName:       "clickup_team_guest.a",
				ImportState:        true,
				ImportStateId:      "t/1:g#2",
				ImportStatePersist: false,
			},
		},
	})

	m.assertSeen(t, "GET /v2/team/t%2F1/user/u%232", "GET /v2/team/t%2F1/guest/g%232")
}
