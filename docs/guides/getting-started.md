---
page_title: "Getting Started - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  End-to-end getting started guide for managing ClickUp workspaces, spaces, folders, lists, tasks, views, goals, webhooks, and chat channels with Terraform or OpenTofu.
---

# Getting Started

This guide walks through configuring the Terraform Provider for ClickUp and provisioning a realistic workspace hierarchy with **Terraform** or **OpenTofu**.

---

## Prerequisites

- **Terraform** >= 1.0 (or **OpenTofu** >= 1.6)
- A ClickUp **Personal API Token** (or OAuth access token)
- Permission to manage the Spaces, Lists, Tasks, Webhooks, and Chat Channels in your ClickUp Workspace

Generate a token in ClickUp under **Settings > Apps > API Token**, then expose it through the `CLICKUP_API_TOKEN` environment variable:

```sh
export CLICKUP_API_TOKEN="pk_1234567_abcdef..."
```

See the [Authentication Guide](authentication.md) for OAuth tokens, endpoint overrides, and security recommendations.

---

## 1. Configure the Provider

```hcl
terraform {
  required_version = ">= 1.0"

  required_providers {
    clickup = {
      source  = "rixlhq/clickup"
      version = "~> 1.0"
    }
  }
}

provider "clickup" {}
```

When `api_token` is omitted, the provider reads `CLICKUP_API_TOKEN`.

---

## 2. Discover the Workspace

Use `clickup_authorized_teams` to look up the Workspace (team) ID instead of hard-coding it:

```hcl
data "clickup_authorized_teams" "current" {}

locals {
  team_id = data.clickup_authorized_teams.current.teams[0].id
}
```

---

## 3. Provision a Space, Folder, List, and Task

```hcl
resource "clickup_space" "engineering" {
  team_id            = local.team_id
  name               = "Engineering"
  multiple_assignees = true
  private            = false

  features = {
    checklists         = { enabled = true }
    custom_fields      = { enabled = true }
    dependency_warning = { enabled = true }
    due_dates = {
      enabled               = true
      remap_closed_due_date = false
      remap_due_dates       = false
      start_date            = true
    }
    portfolios         = { enabled = false }
    remap_dependencies = { enabled = true }
    tags               = { enabled = true }
    time_estimates     = { enabled = true }
    time_tracking      = { enabled = true }
  }
}

resource "clickup_folder" "delivery" {
  space_id = clickup_space.engineering.id
  name     = "Delivery"
}

resource "clickup_list" "sprint" {
  folder_id = clickup_folder.delivery.folder_id
  name      = "Sprint 42"
  content   = "Active sprint items and deliverables"
}

resource "clickup_task" "infra_task" {
  list_id     = clickup_list.sprint.id
  name        = "Automate Infrastructure"
  description = "Provision cloud infrastructure and CI/CD pipelines"
  priority    = 1
  status      = "to do"

  assignees = {
    add = [123456]
  }
}
```

Use `clickup_folderless_list` for Lists that live directly in a Space without a Folder.

---

## 4. Add Views, Goals, Webhooks, and Chat Channels

```hcl
resource "clickup_webhook" "task_alerts" {
  team_id  = 123456
  endpoint = "https://hooks.example.com/clickup"
  events   = ["taskCreated", "taskUpdated", "taskDeleted"]
  space_id = clickup_space.engineering.id
}

resource "clickup_chat_channel" "devops" {
  workspace_id = "123456"
  name         = "devops-alerts"
  description  = "Deployment and incident notifications"
  visibility   = "PUBLIC"
}
```

- **Views**: `clickup_view`, `clickup_folder_view`, `clickup_list_view`, and `clickup_space_view` — see [Managing Views](managing-views.md).
- **Goals / OKRs**: `clickup_goal` and `clickup_key_result` — see [Goals and OKRs](goals-and-okrs.md).
- **Time tracking**: `clickup_time_entry` and `clickup_task_time` — see [Time Tracking](time-tracking.md).
- **Communication**: `clickup_task_comment`, `clickup_list_comment`, `clickup_view_comment`, and `clickup_comment_reply`.

The `clickup_chat_channel` resource uses the ClickUp Public API V3 and takes `workspace_id` as a string; the V2 webhook resource takes a numeric `team_id`.

---

## 5. Look Up Existing Data

Data sources cover nearly the full ClickUp V2 API surface, for example:

```hcl
data "clickup_spaces" "all" {
  team_id = tonumber(local.team_id)
}

data "clickup_tasks" "open" {
  list_id = tonumber(clickup_list.sprint.id)
}

output "open_task_count" {
  value = length(data.clickup_tasks.open.tasks)
}
```

Note that some data source attributes are numeric even when the matching resource uses strings, which is why the example uses `tonumber()` for `team_id` and `list_id`. Some data sources return the raw JSON response in a `result` string; parse it with `jsondecode()`.

---

## 6. Import Existing Resources

Bring resources created in the ClickUp UI under Terraform management using `terraform import` or declarative `import` blocks. See the [Importing Existing Resources Guide](importing-existing-resources.md) for ID formats and examples.

---

## Next Steps

- [Authentication Guide](authentication.md) — tokens, environment variables, and API endpoint overrides.
- [Managing Views](managing-views.md) — Workspace, Space, Folder, and List views with columns, filters, grouping, and sorting.
- [Goals and OKRs](goals-and-okrs.md) — Goals, Key Results, owners, progress, and Goal data sources.
- [Time Tracking](time-tracking.md) — time entries, task time intervals, running timers, and time-in-status data sources.
- [Importing Existing Resources](importing-existing-resources.md) — adopt existing ClickUp objects with `import` blocks or `terraform import`.
- [API Coverage](api-coverage.md) — map ClickUp API V2 and V3 endpoints to provider resources and data sources.
- Browse the full resource and data source reference in the sidebar.
