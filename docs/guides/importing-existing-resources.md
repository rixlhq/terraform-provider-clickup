---
page_title: "Importing Existing Resources - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  Import existing ClickUp Spaces, Folders, Lists, Tasks, Views, Webhooks, Chat Channels, Comments, Goals, Time Entries, guests, and users into Terraform state with import blocks or terraform import.
---

# Importing Existing Resources

The ClickUp Terraform Provider supports importing existing ClickUp objects into Terraform state so you can adopt resources created in the ClickUp UI without recreating them.

This works with **Terraform** and **OpenTofu**.

---

## Declarative Import with `import` Blocks

Use an `import` block (Terraform >= 1.5, OpenTofu >= 1.6) alongside a resource configuration:

```hcl
import {
  to = clickup_space.engineering
  id = "901234567"
}

resource "clickup_space" "engineering" {
  team_id            = "123456"
  name               = "Engineering"
  multiple_assignees = true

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
```

Then run:

```sh
terraform plan
terraform apply
```

---

## Imperative Import with `terraform import`

```sh
terraform import clickup_space.engineering 901234567
terraform import clickup_task.infra_task abc123
```

Every resource page documents its import example in the **Import** section.

---

## Import ID Formats

Most resources use a single ClickUp ID. Resources scoped under a parent use a colon-separated `parent_id:child_id` format.

| Resource | Import ID format | Example |
| :--- | :--- | :--- |
| `clickup_space` | `space_id` | `901234567` |
| `clickup_space_tag` | `space_id:tag_name` | `901234567:urgent` |
| `clickup_folder` | `folder_id` | `901234567` |
| `clickup_list` | `list_id` | `901234567` |
| `clickup_folderless_list` | `list_id` | `901234567` |
| `clickup_task` | `task_id` | `abc123` |
| `clickup_task_checklist` | `task_id:checklist_id` | `abc123:123456` |
| `clickup_checklist_item` | `checklist_id:checklist_item_id` | `901234567:123456` |
| `clickup_task_comment` | `task_id:comment_id` | `abc123:123456` |
| `clickup_list_comment` | `list_id:comment_id` | `901234567:123456` |
| `clickup_view_comment` | `view_id:comment_id` | `view_123:123456` |
| `clickup_comment_reply` | `parent_comment_id:comment_id` | `comment_123:123456` |
| `clickup_view` | `view_id` | `901234567` |
| `clickup_folder_view` | `view_id` | `901234567` |
| `clickup_list_view` | `view_id` | `901234567` |
| `clickup_space_view` | `view_id` | `901234567` |
| `clickup_goal` | `goal_id` | `9a8b7c6d-1234-5678-90ab-cdef12345678` |
| `clickup_key_result` | `goal_id:key_result_id` | `9a8b7c6d-1234-5678-90ab-cdef12345678:123456` |
| `clickup_time_entry` | `team_id:timer_id` | `123456:timer_123` |
| `clickup_task_time` | `task_id:interval_id` | `abc123:123456` |
| `clickup_webhook` | `team_id:webhook_id` | `123456:webhook_123` |
| `clickup_chat_channel` | `workspace_id:channel_id` | `123456:channel_abc123` |
| `clickup_team_user` | `team_id:user_id` | `123456:123456` |
| `clickup_team_guest` | `team_id:guest_id` | `123456:guest_123` |
| `clickup_user_group` | `group_id` | `123456` |

Association resources (`clickup_task_dependency`, `clickup_task_link`, `clickup_task_tag`, `clickup_task_custom_field`, `clickup_task_guest`, `clickup_folder_guest`, `clickup_list_guest`, and `clickup_list_task`) are created with POST and deleted with DELETE only. They do not support `terraform import`; define the association directly in configuration instead.

---

## Removing a Resource from State Without Destroying It

To stop managing an existing ClickUp object in Terraform while keeping it in ClickUp, use the declarative `removed` block (Terraform >= 1.7, OpenTofu >= 1.7):

```hcl
removed {
  from = clickup_task.infra_task

  lifecycle {
    destroy = false
  }
}
```

Alternatively, remove the resource block from configuration and run:

```sh
terraform state rm clickup_task.infra_task
```

Use the alternative when you also want to avoid refreshing the resource during the next plan.

---

## Related Guides

- [Getting Started](getting-started.md)
- [Managing Views](managing-views.md)
- [Goals and OKRs](goals-and-okrs.md)
- [Time Tracking](time-tracking.md)
- [API Coverage](api-coverage.md)
