package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
)

//nolint:funlen // acceptance test with mock handlers
func TestAccTaskTime_basic(t *testing.T) {
	ts := clickupclient.NewTestServer()
	defer ts.Close()

	var mu sync.Mutex
	start := int64(1700000000000)
	end := int64(1700003600000)
	duration := int64(3600000)
	exists := true
	deleted := false

	ts.Register("POST", "/v2/task/t1/time", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]int64
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		start, end, duration = payload["start"], payload["end"], payload["time"]
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"int1"}`))
	})
	ts.Register("GET", "/v2/task/t1/time", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		s, e, d, ok := start, end, duration, exists
		mu.Unlock()
		intervals := []map[string]any{
			{
				"id":         "other",
				"start":      "1600000000000",
				"end":        "1600000001000",
				"time":       "1000",
				"source":     "manual",
				"date_added": "1600000001000",
			},
		}
		if ok {
			intervals = append(intervals, map[string]any{
				"id":         "int1",
				"start":      strconv.FormatInt(s, 10),
				"end":        strconv.FormatInt(e, 10),
				"time":       strconv.FormatInt(d, 10),
				"source":     "manual",
				"date_added": "1700003600000",
			})
		}
		body, err := json.Marshal(map[string]any{
			"data": []map[string]any{
				{
					"user":      map[string]any{"id": 1},
					"time":      d,
					"intervals": intervals,
				},
			},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	ts.Register("PUT", "/v2/task/t1/time/int1", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]int64
		_ = json.NewDecoder(r.Body).Decode(&payload)
		mu.Lock()
		start, end, duration = payload["start"], payload["end"], payload["time"]
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	ts.Register("DELETE", "/v2/task/t1/time/int1", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		exists = false
		deleted = true
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})

	createCfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
resource "clickup_task_time" "test" {
  task_id = "t1"
  start   = 1700000000000
  end     = 1700003600000
  time    = 3600000
}
`, ts.URL)

	updateCfg := fmt.Sprintf(`
provider "clickup" {
  base_url  = "%s"
  api_token = "pk_test"
}
resource "clickup_task_time" "test" {
  task_id = "t1"
  start   = 1700000000000
  end     = 1700007200000
  time    = 7200000
}
`, ts.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: createCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_task_time.test", "interval_id", "int1"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "task_id", "t1"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "start", "1700000000000"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "end", "1700003600000"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "time", "3600000"),
				),
			},
			{
				Config: updateCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("clickup_task_time.test", "interval_id", "int1"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "end", "1700007200000"),
					resource.TestCheckResourceAttr("clickup_task_time.test", "time", "7200000"),
				),
			},
		},
	})

	mu.Lock()
	defer mu.Unlock()
	if !deleted {
		t.Fatal("expected DELETE /v2/task/t1/time/int1 to be called")
	}
}
