package provider_test

import (
	"net/http"
	"slices"
	"testing"
)

func TestAccGoalUpdate_owners(t *testing.T) {
	m := newUpdMock(t, func(m *updMock, method, _ string, body map[string]any) {
		if method == http.MethodGet {
			return
		}
		goal, ok := m.obj["goal"].(map[string]any)
		if !ok {
			goal = map[string]any{"id": "g1", "team_id": "9", "owners": []any{}}
			m.obj["goal"] = goal
		}
		if method == http.MethodPost {
			goal["owners"] = objects("id", body["owners"])
		}
		goal["owners"] = addRem(goal["owners"], map[string]any{"add": body["add_owners"], "rem": body["rem_owners"]})
		for _, k := range []string{"name", attrDescription, "color", "due_date", "multiple_owners"} {
			if v, ok := body[k]; ok {
				goal[k] = v
			}
		}
	})
	cfg := func(attrs string) string {
		return m.config(`resource "clickup_goal" "g" {
  team_id = "9"
  name    = "g"
  description     = "d"
  color           = "#fff"
  due_date        = 1
  multiple_owners = true
` + attrs + `
}`)
	}
	runSteps(t,
		m.step(cfg(`owners = [1, 2]`), `POST /v2/team/9/goal {"color":"#fff","description":"d","due_date":1,"multiple_owners":true,"name":"g","owners":[1,2]}`),
		m.step(cfg(`owners = [3, 2]`), `PUT /v2/goal/g1 {"add_owners":[3],"color":"#fff","description":"d","due_date":1,"name":"g","rem_owners":[1]}`),
		m.step(cfg(`
  owners     = [3, 4]
  add_owners = [4]
  rem_owners = [2]`), `PUT /v2/goal/g1 {"add_owners":[4],"color":"#fff","description":"d","due_date":1,"name":"g","rem_owners":[2]}`),
	)
}

func TestAccUserGroupUpdate_members(t *testing.T) {
	m := newUpdMock(t, func(m *updMock, method, _ string, body map[string]any) {
		if method == http.MethodPost {
			m.obj["groups"] = []any{map[string]any{"id": "g1", "name": "n", "handle": "h", "members": objects("id", body["members"])}}
			m.obj["id"] = "g1"
		}
		if method == http.MethodPut {
			groups := asList(m.obj["groups"])
			if i := slices.IndexFunc(groups, func(any) bool { return true }); i >= 0 {
				if g, ok := groups[i].(map[string]any); ok {
					g["members"] = addRem(g["members"], body["members"])
				}
			}
		}
	})
	cfg := func(attrs string) string {
		return m.config(`resource "clickup_user_group" "g" {
  team_id = "9"
  name    = "n"
  handle  = "h"
` + attrs + `
}`)
	}
	runSteps(t,
		m.step(cfg(`members = { add = [1, 2] }`), `POST /v2/team/9/group {"handle":"h","members":[1,2],"name":"n"}`),
		m.step(cfg(`members = { add = [2, 3] }`), `PUT /v2/group/g1 {"handle":"h","members":{"add":[3],"rem":[1]},"name":"n"}`),
	)
}
