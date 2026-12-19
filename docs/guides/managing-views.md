---
page_title: "Managing Views - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  Create and configure ClickUp views with Terraform or OpenTofu using clickup_view, clickup_space_view, clickup_folder_view, and clickup_list_view, including columns, filters, grouping, sorting, settings, parent location, and team sidebar.
---

# Managing Views

ClickUp **Views** control how tasks are displayed and filtered at each level of the ClickUp hierarchy. The provider exposes one resource per view location so that a view lives next to the Space, Folder, or List it belongs to.

| Resource | Required scope attribute | ClickUp endpoint | Typical use |
| :--- | :--- | :--- | :--- |
| `clickup_view` | `team_id` (String) | `POST /v2/team/{team_id}/view` | Workspace-level ("Everything") views |
| `clickup_space_view` | `space_id` (String) | `POST /v2/space/{space_id}/view` | Views shared across all Lists in a Space |
| `clickup_folder_view` | `folder_id` (String) | `POST /v2/folder/{folder_id}/view` | Views for all Lists in a Folder |
| `clickup_list_view` | `list_id` (String) | `POST /v2/list/{list_id}/view` | Views for a single List |

All four resources share the same view configuration blocks: `columns`, `divide`, `filters`, `grouping`, `settings`, `sorting`, and `team_sidebar`, plus `name` and `type`. Each resource also exposes a computed `view_id` and an optional computed `parent` block.

The scope attributes (`team_id`, `space_id`, `folder_id`, and `list_id` on view resources) are **strings**. Pass IDs directly from parent resources, for example `clickup_list.sprint.id` or `clickup_folder.delivery.folder_id`.

---

## Create a Workspace View

The following example defines a complete list view at the Workspace level with columns, a status filter, grouping, sorting, and sidebar settings:

```hcl
resource "clickup_view" "engineering_backlog" {
  team_id = "123456"
  name    = "Engineering Backlog"
  type    = "list"

  columns = {
    fields = [
      { field = "name", width = 320 },
      { field = "status", idx = 1 },
      { field = "priority", idx = 2 },
      { field = "assignee", idx = 3 },
      { field = "dueDate", idx = 4 },
    ]
  }

  divide = {
    collapsed = []
  }

  filters = {
    op          = "AND"
    search      = ""
    show_closed = false
    fields = [
      {
        field  = "status"
        op     = "ANY"
        values = jsonencode(["in progress", "review"])
      },
    ]
  }

  grouping = {
    collapsed = []
    dir       = 1
    field     = "status"
    ignore    = false
  }

  settings = {
    me_checklists             = false
    me_comments               = false
    me_subtasks               = false
    show_assignees            = true
    show_closed_subtasks      = false
    show_images               = true
    show_subtask_parent_names = false
    show_subtasks             = 1
    show_task_locations       = true
  }

  sorting = {
    fields = [
      { field = "dueDate", dir = 1, idx = 0 },
      { field = "priority", dir = -1, idx = 1 },
    ]
  }

  team_sidebar = {
    assigned_comments = true
    assignees         = ["123456"]
    unassigned_tasks  = true
  }
}
```

### Notes on the configuration

- **All top-level blocks are required** by the schema, even when they are empty. Use `fields = []` in `filters` and `collapsed = []` in `divide` or `grouping` to disable a feature.
- **`filters.fields[].values` is a JSON-encoded string.** Use `jsonencode()` for strings, lists, numbers, or objects. For example, `jsonencode(["in progress", "review"])` filters for tasks in either status.
- **Custom Field columns** use the `cf_` prefix, for example `cf_12345678-1234-1234-1234-1234567890ab`.
- **`grouping.dir`, `sorting.fields[].dir`, and `divide.dir`** use `1` for ascending and `-1` for descending.
- **`settings.show_subtasks`** accepts `1` (separate), `2` (expanded), or `3` (collapsed).
- **`columns.fields`** can include optional `name`, `display`, `hidden`, `idx`, and `width` attributes in addition to the required `field`.

---

## Create Space, Folder, and List Views

Use the scoped view resources to create views directly under a Space, Folder, or List. The shared `locals` keep the repeated view configuration concise while producing a complete configuration:

```hcl
locals {
  view_columns = {
    fields = [
      { field = "name", width = 300 },
      { field = "status", idx = 1 },
      { field = "priority", idx = 2 },
      { field = "assignee", idx = 3 },
      { field = "dueDate", idx = 4 },
    ]
  }

  view_divide = {
    collapsed = []
  }

  view_filters = {
    op          = "AND"
    search      = ""
    show_closed = false
    fields      = []
  }

  view_grouping = {
    collapsed = []
    dir       = 1
    field     = "status"
    ignore    = false
  }

  view_settings = {
    me_checklists             = false
    me_comments               = false
    me_subtasks               = false
    show_assignees            = true
    show_closed_subtasks      = false
    show_images               = true
    show_subtask_parent_names = false
    show_subtasks             = 1
    show_task_locations       = true
  }

  view_sorting = {
    fields = [
      { field = "dueDate", dir = 1, idx = 0 },
    ]
  }

  view_sidebar = {
    assigned_comments = true
    assignees         = []
    unassigned_tasks  = true
  }
}

resource "clickup_space_view" "engineering_board" {
  space_id = clickup_space.engineering.id
  name     = "Engineering Board"
  type     = "board"

  columns      = local.view_columns
  divide       = local.view_divide
  filters      = local.view_filters
  grouping     = local.view_grouping
  settings     = local.view_settings
  sorting      = local.view_sorting
  team_sidebar = local.view_sidebar
}

resource "clickup_folder_view" "delivery_calendar" {
  folder_id = clickup_folder.delivery.folder_id
  name      = "Delivery Calendar"
  type      = "calendar"

  columns      = local.view_columns
  divide       = local.view_divide
  filters      = local.view_filters
  grouping     = local.view_grouping
  settings     = local.view_settings
  sorting      = local.view_sorting
  team_sidebar = local.view_sidebar
}

resource "clickup_list_view" "sprint_board" {
  list_id = clickup_list.sprint.id
  name    = "Sprint Board"
  type    = "board"

  columns      = local.view_columns
  divide       = local.view_divide
  filters      = local.view_filters
  grouping     = local.view_grouping
  settings     = local.view_settings
  sorting      = local.view_sorting
  team_sidebar = local.view_sidebar
}
```

You can mix different `type` values across scopes. Supported view types include `list`, `board`, `calendar`, `table`, `timeline`, `workload`, `activity`, `map`, `conversation`, and `gantt`.

---

## Parent Location

The optional `parent` block records where a view lives in the ClickUp hierarchy. ClickUp computes it from the endpoint used to create the view, so you normally omit it for new views. Setting it explicitly is useful when you need to move an existing view (for example one adopted with `terraform import`) to another Workspace, Space, Folder, or List:

| `parent.type` | Location |
| :--- | :--- |
| `7` | Workspace (Everything level) |
| `4` | Space |
| `5` | Folder |
| `6` | List |

Using the shared locals from the previous section, this complete resource configures an existing view to live in a Space:

```hcl
resource "clickup_view" "relocated_board" {
  team_id = "123456"
  name    = "Relocated Board"
  type    = "board"

  parent = {
    id   = clickup_space.engineering.id
    type = 4
  }

  columns      = local.view_columns
  divide       = local.view_divide
  filters      = local.view_filters
  grouping     = local.view_grouping
  settings     = local.view_settings
  sorting      = local.view_sorting
  team_sidebar = local.view_sidebar
}
```

> **Tip:** When creating a new view, prefer the scoped resource for its actual location (`clickup_space_view`, `clickup_folder_view`, or `clickup_list_view`) and let ClickUp compute `parent`. Use `clickup_view` for Workspace-level views and for explicit moves of existing views.

---

## View Configuration Reference

| Block | Key attributes | Notes |
| :--- | :--- | :--- |
| `columns` | `fields` (list of objects with required `field` plus optional `name`, `display`, `hidden`, `idx`, `width`) | Controls visible columns and their order. |
| `divide` | `collapsed` (required list of strings), optional `field`, `dir` | Collapses divided groups; `dir` is `1` or `-1`. |
| `filters` | `op` (`AND` or `OR`), `search`, `show_closed`, `fields` (list of filter objects) | Each filter object needs `field`; `values` must be JSON-encoded with `jsonencode()`. |
| `grouping` | `field`, `dir`, `collapsed`, `ignore` | Common `field` values include `status`, `priority`, `assignee`, `tag`, and `dueDate`, or `none` to disable grouping. |
| `settings` | `me_checklists`, `me_comments`, `me_subtasks`, `show_assignees`, `show_closed_subtasks`, `show_images`, `show_subtask_parent_names`, `show_subtasks`, `show_task_locations` | All required booleans/number; optional `collapse_empty_columns` is a string and may be omitted. |
| `sorting` | `fields` (list of objects with required `field` plus optional `dir`, `idx`) | Use `dir = 1` for ascending and `-1` for descending. |
| `team_sidebar` | `assignees` (list of string user IDs), `assigned_comments`, `unassigned_tasks` | Controls the sidebar tasks shown alongside the view. |

---

## Inspect Views with Data Sources

- `clickup_view` returns the raw `result` JSON string for a single view.
- `clickup_view_tasks` returns the raw `result` JSON string for tasks in a view.
- `clickup_folder_views`, `clickup_list_views`, `clickup_space_views`, and `clickup_team_views` list views for a Folder, List, Space, or Workspace.

```hcl
data "clickup_view" "sprint_board" {
  view_id = clickup_list_view.sprint_board.view_id
}

output "sprint_board_type" {
  value = jsondecode(data.clickup_view.sprint_board.result).view.type
}
```

Raw JSON responses can also be inspected in full by passing `data.clickup_view.sprint_board.result` to `jsondecode()` in a `terraform console` session or an output.

---

## Importing Views

All four view resources import using the ClickUp **view ID**:

```sh
terraform import clickup_view.engineering_backlog 901234567
terraform import clickup_folder_view.delivery_calendar 901234567
terraform import clickup_list_view.sprint_board 901234567
terraform import clickup_space_view.engineering_board 901234567
```

See the [Importing Existing Resources Guide](importing-existing-resources.md) for more ID formats and declarative `import` blocks.

---

## Related Guides

- [Getting Started](getting-started.md)
- [Goals and OKRs](goals-and-okrs.md)
- [Time Tracking](time-tracking.md)
- [API Coverage](api-coverage.md)
