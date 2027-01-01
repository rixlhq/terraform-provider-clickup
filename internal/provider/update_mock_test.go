package provider_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// updMock is a stateful single-object ClickUp mock that records every write.
type updMock struct {
	*httptest.Server

	mu     sync.Mutex
	obj    map[string]any
	writes []string
	// fail makes the next write with this "METHOD path" return HTTP 400.
	fail string
}

func newUpdMock(t *testing.T, handle func(m *updMock, method, path string, body map[string]any)) *updMock {
	t.Helper()
	m := &updMock{obj: map[string]any{}}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		body := map[string]any{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		path := r.URL.EscapedPath()
		if r.Method != http.MethodGet {
			key := r.Method + " " + path
			if key == m.fail {
				m.fail = ""
				http.Error(w, `{"err":"boom"}`, http.StatusBadRequest)
				return
			}
			canon, err := json.Marshal(body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			m.writes = append(m.writes, key+" "+string(canon))
		}
		handle(m, r.Method, path, body)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(m.obj); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(m.Close)
	return m
}

func (m *updMock) config(s string) string {
	return `provider "clickup" {
  base_url  = "` + m.URL + `"
  api_token = "pk"
}
` + s
}

func (m *updMock) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writes = nil
}

// wrote asserts the exact set of writes since the last reset, ignoring order.
func (m *updMock) wrote(want ...string) resource.TestCheckFunc {
	return m.check(func(t []string) bool {
		got := slices.Sorted(slices.Values(t))
		return reflect.DeepEqual(got, slices.Sorted(slices.Values(want)))
	}, want)
}

// addRem applies a ClickUp {add, rem} update to a list of {"id": x} objects and
// returns it reversed, as the API does not preserve request order.
func addRem(cur, change any) []any {
	c, ok := change.(map[string]any)
	if !ok {
		return asList(cur)
	}
	rem := asList(c["rem"])
	out := []any{}
	for _, item := range asList(cur) {
		if obj, ok := item.(map[string]any); ok && !slices.Contains(rem, obj["id"]) {
			out = append(out, obj)
		}
	}
	for _, id := range asList(c["add"]) {
		out = append(out, map[string]any{"id": id})
	}
	slices.Reverse(out)
	return out
}

func asList(v any) []any {
	l, ok := v.([]any)
	if !ok {
		return []any{}
	}
	return l
}

func objects(key string, values any) []any {
	list := asList(values)
	out := make([]any, 0, len(list))
	for _, v := range list {
		out = append(out, map[string]any{key: v})
	}
	slices.Reverse(out)
	return out
}

func lastSegment(path string) string {
	s, err := url.PathUnescape(path[strings.LastIndex(path, "/")+1:])
	if err != nil {
		return ""
	}
	return s
}
