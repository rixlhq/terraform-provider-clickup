---
page_title: "Time Tracking - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  Manage ClickUp time entries and tracked task time with Terraform or OpenTofu using clickup_time_entry and clickup_task_time, and query running entries, tracked time, tags, and time-in-status data sources.
---

# Time Tracking

The provider separates ClickUp time tracking into two resources:

- `clickup_time_entry` manages a Workspace-level time entry through `/v2/team/{team_id}/time_entries`.
- `clickup_task_time` manages a tracked time interval on a specific task through `/v2/task/{task_id}/time`.

All timestamps are **Unix milliseconds** and durations are **milliseconds** (one hour is `3600000`).

---

## Workspace ID and Type Differences

Discover the Workspace ID once per configuration:

```hcl
data "clickup_authorized_teams" "current" {}

locals {
  team_id = data.clickup_authorized_teams.current.teams[0].id
}
```

`clickup_time_entry.team_id` is a **String**, matching most other resources. Several typed time-tracking data sources accept `team_id` as a **Number**, so wrap the local value with `tonumber()` when passing it to those data sources:

| Object | `team_id` type |
| :--- | :--- |
| `clickup_time_entry` resource | String |
| `clickup_time_entries`, `clickup_bulk_time_in_status`, `clickup_task_time_in_status` data sources | String |
| `clickup_time_entry`, `clickup_running_time_entry`, `clickup_time_entry_history`, `clickup_time_entry_tags` data sources | Number |
| `clickup_tracked_time.team_id` | Number (only needed when `custom_task_ids = true`) |

---

## Create a Workspace Time Entry

The `clickup_time_entry` resource requires `team_id`, `start`, and `duration`. Optional attributes control billing, the assignee, description, tags, and the associated task:

```hcl
resource "clickup_time_entry" "infra_work" {
  team_id     = local.team_id
  start       = 1735689600000
  duration    = 3600000
  description = "Provisioned ClickUp resources with Terraform"
  billable    = true
  assignee    = 123456
  tags        = ["terraform", "platform"]
}
```

- If both `start` and `end` are provided, ClickUp ignores `duration`; keep `duration` consistent with the time range because it is required by the resource schema.
- `assignee` is a numeric ClickUp user ID. Workspace members can normally only log time for themselves; Workspace owners and admins can assign entries to other users.
- `tag_action` accepts `add`, `remove`, or `replace` when updating tags on an existing entry.
- `tid` can associate a Workspace time entry with a task when needed.

---

## Track Time on a Task

Use `clickup_task_time` for the task time-tracking endpoint. All three time attributes (`start`, `end`, and `time`) are required and expressed in milliseconds:

```hcl
resource "clickup_task_time" "infra_work" {
  task_id = clickup_task.infra_task.task_id
  start   = 1735689600000
  end     = 1735693200000
  time    = 3600000
}
```

- `task_id` requires replacement when changed.
- `start`, `end`, and `time` can be updated in place.
- The computed `interval_id` identifies the tracked interval and is used with `terraform import`.

---

## Query Time Tracking Data

The provider includes both typed data sources and raw JSON data sources for time tracking.

| Data source | Returns | Required input |
| :--- | :--- | :--- |
| `clickup_time_entry` | Typed `data` object for one time entry | `team_id` (Number), `timer_id` (String) |
| `clickup_time_entries` | Raw JSON `result` string for a date range and filters | `team_id` (String); optional `start_date`, `end_date`, `assignee`, `task_id`, `list_id`, `space_id`, `folder_id`, and include flags (strings) |
| `clickup_running_time_entry` | Typed `data` object for the currently running entry | `team_id` (Number); optional `assignee` (Number) |
| `clickup_tracked_time` | Typed `data` list per user with `time` and `intervals` | `task_id` (String); optional `custom_task_ids`, `team_id` (Number) |
| `clickup_time_entry_tags` | Typed `data` list of time entry tags | `team_id` (Number) |
| `clickup_time_entry_history` | Time entry history for one entry | `team_id` (Number), `timer_id` (String) |
| `clickup_bulk_time_in_status` | Raw JSON `result` string for multiple tasks | `task_ids` (List of String); optional `custom_task_ids`, `team_id` (String) |
| `clickup_task_time_in_status` | Raw JSON `result` string for one task | `task_id` (String); optional `custom_task_ids`, `team_id` (String) |

### List time entries in a date range

`clickup_time_entries` returns the raw JSON response as a string. Parse it with `jsondecode()` and read the `data` list:

```hcl
data "clickup_time_entries" "february" {
  team_id    = local.team_id
  start_date = "1738368000000"
  end_date   = "1740787200000"
}

output "february_time_entry_ids" {
  value = [for entry in jsondecode(data.clickup_time_entries.february.result).data : entry.id]
}
```

### Read a single time entry

Use the computed `timer_id` from the resource with the typed `clickup_time_entry` data source:

```hcl
data "clickup_time_entry" "infra_work" {
  team_id                = tonumber(local.team_id)
  timer_id               = clickup_time_entry.infra_work.timer_id
  include_location_names = true
}

output "infra_work_duration_ms" {
  value = data.clickup_time_entry.infra_work.data.duration
}
```

### Check the running timer and tracked task time

```hcl
data "clickup_running_time_entry" "current" {
  team_id  = tonumber(local.team_id)
  assignee = 123456
}

output "running_entry_description" {
  value = try(data.clickup_running_time_entry.current.data.description, null)
}

data "clickup_tracked_time" "infra_task" {
  task_id = clickup_task.infra_task.task_id
}

output "tracked_time_by_user" {
  value = {
    for entry in data.clickup_tracked_time.infra_task.data :
    entry.user.username => entry.time
  }
}
```

### List time entry tags and time in status

```hcl
data "clickup_time_entry_tags" "all" {
  team_id = tonumber(local.team_id)
}

output "time_entry_tag_names" {
  value = [for tag in data.clickup_time_entry_tags.all.data : tag.name]
}

data "clickup_task_time_in_status" "infra_task" {
  task_id = clickup_task.infra_task.task_id
}

output "infra_task_status_history" {
  value = jsondecode(data.clickup_task_time_in_status.infra_task.result).status_history
}
```

---

## Importing Time Tracking Resources

Import a Workspace time entry by `team_id:timer_id` and a task time interval by `task_id:interval_id`:

```sh
terraform import clickup_time_entry.infra_work 123456:timer_123
terraform import clickup_task_time.infra_work abc123:123456
```

See the [Importing Existing Resources Guide](importing-existing-resources.md) for declarative `import` blocks and other resource ID formats.

---

## Related Guides

- [Getting Started](getting-started.md)
- [Managing Views](managing-views.md)
- [Goals and OKRs](goals-and-okrs.md)
- [API Coverage](api-coverage.md)
