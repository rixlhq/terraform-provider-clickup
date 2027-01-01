package provider

// resourceDescriptions maps ClickUp resource schema names to concise Registry
// page descriptions. Entries are applied when a resource schema does not
// define its own top-level MarkdownDescription.
var resourceDescriptions = map[string]string{
	"folder":          "Manages a ClickUp folder within a space. Use folders to group lists and organize projects inside a ClickUp workspace.",
	"folder_view":     "Manages a ClickUp view scoped to a folder, including its layout, filters, sorting, grouping, and visible columns.",
	"folderless_list": "Manages a ClickUp list that lives directly in a space without a folder. Removing a previously configured `content`, `due_date`, `priority`, `assignee` or `status` clears it in ClickUp.",
	"goal":            "Manages a ClickUp goal in a workspace (team), including its name, description, owners, color, and due date. Changing `owners` adds and removes owners accordingly. ClickUp only accepts `multiple_owners` on create, so changing it is an error.",
	"list":            "Manages a ClickUp list inside a folder, including its name, content, status, priority, assignees, and due date. Removing a previously configured `content`, `due_date`, `priority`, `assignee` or `status` clears it in ClickUp.",
	"list_comment":    "Manages a comment on a ClickUp list, with optional assignee, notifications, and resolution state.",
	"list_view":       "Manages a ClickUp view scoped to a list, including its layout, filters, sorting, grouping, and visible columns.",
	"space":           "Manages a ClickUp space within a workspace (team), including its name, privacy, assignees, and enabled features.",
	"space_tag":       "Manages a ClickUp space tag, including its name and foreground and background colors.",
	"space_view":      "Manages a ClickUp view scoped to a space, including its layout, filters, sorting, grouping, and visible columns.",
	"task":            "Manages a ClickUp task in a list, including its status, priority, assignees, dates, tags, checklists, and custom fields. In `assignees`, `group_assignees` and `watchers`, `add` is the desired membership and `rem` lists extra IDs to remove. Changes to `tags`, `custom_fields` and `links_to` are applied on update. Removing a previously configured `links_to` removes the link, and removing `description`, `due_date`, `start_date`, `priority`, `points` or `time_estimate` clears it in ClickUp.",
	"task_comment":    "Manages a comment on a ClickUp task, supporting plain-text or Markdown content and optional notifications.",
	"user_group":      "Manages a ClickUp user group in a workspace (team), including its name, handle, and member additions and removals. In `members`, `add` is the desired membership and `rem` lists extra user IDs to remove.",
	"view":            "Manages a ClickUp view at the workspace (team) level, including its type, grouping, sorting, filters, and columns.",
	"view_comment":    "Manages a comment on a ClickUp view, with optional notifications and resolution state.",
	"webhook":         "Manages a ClickUp webhook for a workspace (team), subscribing an HTTP endpoint to ClickUp task, list, folder, space, or goal events.",
}

// dataSourceDescriptions maps ClickUp data source schema names to concise
// Registry page descriptions. Entries are applied when a data source schema
// does not define its own top-level MarkdownDescription.
var dataSourceDescriptions = map[string]string{
	"accessible_custom_fields": "Retrieves the custom fields available to a ClickUp list, including their IDs, names, types, and options.",
	"authorized_teams":         "Retrieves the ClickUp workspaces (teams) that the configured API token can access.",
	"authorized_user":          "Retrieves the ClickUp user profile associated with the configured API token.",
	"bulk_time_in_status":      "Retrieves time-in-status totals for multiple ClickUp tasks as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"chat_view_comments":       "Retrieves the comments on a ClickUp chat view.",
	"custom_items":             "Retrieves the custom task types (custom items) defined in a ClickUp workspace (team).",
	"custom_roles":             "Retrieves the custom roles defined in a ClickUp workspace (team).",
	"filtered_team_tasks":      "Retrieves ClickUp tasks across a workspace (team) filtered by status, assignees, tags, due dates, and other criteria.",
	"folder":                   "Retrieves a ClickUp folder by ID as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"folder_available_fields":  "Retrieves the custom fields available to a ClickUp folder.",
	"folder_templates":         "Retrieves the folder templates defined in a ClickUp workspace (team).",
	"folder_views":             "Retrieves the views belonging to a ClickUp folder.",
	"folderless_lists":         "Retrieves the lists in a ClickUp space that are not inside a folder.",
	"folders":                  "Retrieves the folders in a ClickUp space.",
	"goal":                     "Retrieves a single ClickUp goal by ID, including its owners, key results, and due date.",
	"goals":                    "Retrieves the goals in a ClickUp workspace (team) as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"guest":                    "Retrieves a ClickUp guest in a workspace (team) by ID, including their permissions and shared items.",
	"list":                     "Retrieves a ClickUp list by ID, including its metadata and status settings.",
	"list_comments":            "Retrieves the comments on a ClickUp list.",
	"list_members":             "Retrieves the members who have access to a ClickUp list.",
	"list_templates":           "Retrieves the list templates defined in a ClickUp workspace (team).",
	"list_views":               "Retrieves the views belonging to a ClickUp list.",
	"lists":                    "Retrieves the lists inside a ClickUp folder.",
	"running_time_entry":       "Retrieves the currently running ClickUp time entry for a workspace (team), if one exists.",
	"shared_hierarchy":         "Retrieves the ClickUp spaces, folders, and lists shared with the configured user in a workspace (team).",
	"space":                    "Retrieves a ClickUp space by ID, including its features and status settings.",
	"space_available_fields":   "Retrieves the custom fields available to a ClickUp space.",
	"space_tags":               "Retrieves the tags defined in a ClickUp space.",
	"space_views":              "Retrieves the views belonging to a ClickUp space.",
	"spaces":                   "Retrieves the spaces in a ClickUp workspace (team).",
	"task":                     "Retrieves a ClickUp task by ID as raw JSON, including its fields, tags, and assignees. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"task_comments":            "Retrieves the comments on a ClickUp task.",
	"task_members":             "Retrieves the members who have access to a ClickUp task.",
	"task_templates":           "Retrieves the task templates defined in a ClickUp workspace (team).",
	"task_time_in_status":      "Retrieves how long a ClickUp task has spent in each status as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"tasks":                    "Retrieves the tasks in a ClickUp list.",
	"team_available_fields":    "Retrieves the custom fields available across a ClickUp workspace (team).",
	"team_views":               "Retrieves the views defined across a ClickUp workspace (team).",
	"threaded_comments":        "Retrieves the threaded replies to a ClickUp comment.",
	"time_entries":             "Retrieves ClickUp time entries for a workspace (team) with date, assignee, location, and billable filters as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"time_entry":               "Retrieves a single ClickUp time entry by ID in a workspace (team).",
	"time_entry_history":       "Retrieves the change history of a ClickUp time entry.",
	"time_entry_tags":          "Retrieves the time entry tags defined in a ClickUp workspace (team).",
	"tracked_time":             "Retrieves the tracked time entries recorded for a ClickUp task.",
	"user":                     "Retrieves a ClickUp user in a workspace (team) by ID, including their profile and role information.",
	"user_groups":              "Retrieves the user groups defined in the ClickUp workspaces accessible to the API token.",
	"view":                     "Retrieves a ClickUp view by ID as raw JSON, including its filters, grouping, and settings. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"view_tasks":               "Retrieves the tasks shown in a ClickUp view as raw JSON. Returns the API response in the `result` string; use `jsondecode()` to parse it.",
	"webhooks":                 "Retrieves the webhooks configured in a ClickUp workspace (team).",
	"workspace_plan":           "Retrieves the plan details for a ClickUp workspace (team).",
	"workspace_seats":          "Retrieves the seat and member usage details for a ClickUp workspace (team).",
}

// resourceDescription returns the configured page description for a resource.
func resourceDescription(name string) string {
	return resourceDescriptions[name]
}

// dataSourceDescription returns the configured page description for a data source.
func dataSourceDescription(name string) string {
	return dataSourceDescriptions[name]
}
