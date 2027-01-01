---
page_title: "Goals and OKRs - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  Manage ClickUp Goals and OKRs with Terraform or OpenTofu using clickup_goal and clickup_key_result, including owners, due dates, target types, steps, linked tasks and Lists, and goal data sources.
---

# Goals and OKRs

ClickUp **Goals** (OKRs) and their **Key Results** (targets) live at the Workspace level. The provider manages them with two resources:

- `clickup_goal` creates and updates a Goal in a Workspace.
- `clickup_key_result` attaches a Key Result (target) to an existing Goal.

Workspace IDs and Goal IDs are **strings**; owner values are numeric ClickUp user IDs. Due dates and other timestamps use Unix milliseconds.

---

## Discover the Workspace and Owners

You can look up the Workspace ID with the `clickup_authorized_teams` data source instead of hard-coding it. Owner IDs are ClickUp user IDs (numbers):

```hcl
data "clickup_authorized_teams" "current" {}

locals {
  team_id  = data.clickup_authorized_teams.current.teams[0].id
  owner_id = 123456
}
```

---

## Create a Goal and Key Results

A `clickup_goal` requires a name, description, color, due date, ownership settings, and at least one owner. Pass the computed `goal_id` to each `clickup_key_result` so Terraform creates the Goal before its Key Results:

```hcl
resource "clickup_goal" "q1_platform" {
  team_id         = local.team_id
  name            = "Q1 platform reliability"
  description     = "Reduce deployment lead time and automate workspace provisioning."
  color           = "#4A90E2"
  due_date        = 1767225600000
  multiple_owners = false
  owners          = [local.owner_id]
}

resource "clickup_key_result" "api_coverage" {
  goal_id     = clickup_goal.q1_platform.goal_id
  name        = "Cover 90% of priority API endpoints"
  owners      = [local.owner_id]
  type        = "number"
  unit        = "endpoints"
  steps_start = 0
  steps_end   = 90
}

resource "clickup_key_result" "migration_progress" {
  goal_id       = clickup_goal.q1_platform.goal_id
  name          = "Complete platform migration"
  owners        = [local.owner_id]
  type          = "percentage"
  unit          = "%"
  steps_start   = 0
  steps_end     = 100
  steps_current = 25
  note          = "Core services migrated to the new workspace layout."
}
```

Key Results can also be linked to existing tasks or Lists so ClickUp can roll up progress automatically. Use the `automatic` type and supply `task_ids` and/or `list_ids`:

```hcl
resource "clickup_key_result" "automated_checks" {
  goal_id     = clickup_goal.q1_platform.goal_id
  name        = "Automate quarterly compliance checks"
  owners      = [local.owner_id]
  type        = "automatic"
  unit        = "tasks"
  steps_start = 0
  steps_end   = 10
  task_ids    = ["abc123", "def456"]
  list_ids    = ["901234567"]
}
```

---

## Goal Resource Reference

| Attribute | Type | Notes |
| :--- | :--- | :--- |
| `team_id` | String (required) | Workspace ID; changing it replaces the Goal. |
| `name` | String (required) | Goal name. |
| `description` | String (required) | Goal description. |
| `color` | String (required) | Hex color such as `#4A90E2`. |
| `due_date` | Number (required) | Unix timestamp in milliseconds. |
| `multiple_owners` | Boolean (required) | Whether the Goal allows multiple owners. ClickUp only accepts it on create, so changing it is an error. |
| `owners` | List of Number (required) | ClickUp user IDs of Goal owners. |
| `add_owners` | List of Number (optional) | Owner IDs to add during updates. |
| `rem_owners` | List of Number (optional) | Owner IDs to remove during updates. |
| `goal_id` | String (optional, computed) | ClickUp-generated Goal UUID. Use `clickup_goal.<name>.goal_id` to reference it from other resources. |

The read-only `goal` object exposes server-side details from ClickUp, including `id`, `name`, `percent_completed`, `archived`, `pretty_url`, `key_results`, `owners`, and `history`.

> **Updating owners:** ClickUp's update endpoint uses incremental owner changes. Use `add_owners` and `rem_owners` to add or remove owners instead of rewriting the `owners` list in place. Name, description, color, and due date can be updated on the existing Goal.

---

## Key Result Resource Reference

| Attribute | Type | Notes |
| :--- | :--- | :--- |
| `goal_id` | String (required) | Parent Goal ID. Changing it forces a new Key Result. |
| `name` | String (required) | Key Result name. |
| `owners` | List of Number (required) | ClickUp user IDs of Key Result owners. |
| `type` | String (required) | One of `number`, `currency`, `boolean`, `percentage`, or `automatic`. Changing it forces a new Key Result. |
| `unit` | String (required) | Unit label such as `endpoints`, `%`, or `tasks`. |
| `steps_start` | Number (required) | Starting value for the target. Changing it forces a new Key Result. |
| `steps_end` | Number (required) | Target value. Changing it forces a new Key Result. |
| `steps_current` | Number (optional, computed) | Current progress value. Updates are applied in place. |
| `note` | String (optional) | Progress note shown in ClickUp. Updates are applied in place. |
| `task_ids` | List of String (optional) | Task IDs to link to the Key Result. |
| `list_ids` | List of String (optional) | List IDs to link to the Key Result. |
| `key_result_id` | String (read-only) | ClickUp-generated Key Result ID. |

---

## Read Goals with Data Sources

Use `clickup_goal` for a typed look at a single Goal and its owners and progress:

```hcl
data "clickup_goal" "q1_platform" {
  goal_id = clickup_goal.q1_platform.goal_id
}

output "q1_platform_name" {
  value = data.clickup_goal.q1_platform.goal.name
}

output "q1_platform_percent_completed" {
  value = data.clickup_goal.q1_platform.goal.percent_completed
}
```

Use `clickup_goals` to list Goals in a Workspace. It returns the raw ClickUp JSON response in `result`; parse it with `jsondecode()`:

```hcl
data "clickup_goals" "all" {
  team_id = local.team_id
}

output "goal_names" {
  value = [for goal in jsondecode(data.clickup_goals.all.result).goals : goal.name]
}
```

---

## Importing Goals and Key Results

Import a Goal by its `goal_id` UUID and a Key Result by `goal_id:key_result_id`:

```sh
terraform import clickup_goal.q1_platform 9a8b7c6d-1234-5678-90ab-cdef12345678
terraform import clickup_key_result.api_coverage 9a8b7c6d-1234-5678-90ab-cdef12345678:123456
```

See the [Importing Existing Resources Guide](importing-existing-resources.md) for declarative `import` blocks and other resource ID formats.

---

## Related Guides

- [Getting Started](getting-started.md)
- [Managing Views](managing-views.md)
- [Time Tracking](time-tracking.md)
- [API Coverage](api-coverage.md)
