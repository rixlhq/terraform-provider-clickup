package main

const (
	categoryWorkspace     = "Workspace & Teams"
	categorySpaces        = "Spaces"
	categoryFoldersLists  = "Folders & Lists"
	categoryTasks         = "Tasks"
	categoryCommunication = "Communication"
	categoryWebhooks      = "Webhooks"
	categoryViews         = "Views"
	categoryGoals         = "Goals & OKRs"
	categoryTime          = "Time Tracking"
	categoryAccess        = "Access & Governance"
)

// categoryGroup maps the docs directory for a resource or data source kind to
// its Registry subcategory per page name.
type categoryGroup struct {
	dir     string
	mapping map[string]string
}

var subcategoryGroups = []categoryGroup{
	{
		dir: "resources",
		mapping: map[string]string{
			"chat_channel":      categoryCommunication,
			"checklist_item":    categoryTasks,
			"comment_reply":     categoryCommunication,
			"folder":            categoryFoldersLists,
			"folder_guest":      categoryAccess,
			"folder_view":       categoryViews,
			"folderless_list":   categoryFoldersLists,
			"goal":              categoryGoals,
			"key_result":        categoryGoals,
			"list":              categoryFoldersLists,
			"list_comment":      categoryCommunication,
			"list_guest":        categoryAccess,
			"list_task":         categoryTasks,
			"list_view":         categoryViews,
			"space":             categorySpaces,
			"space_tag":         categorySpaces,
			"space_view":        categoryViews,
			"task":              categoryTasks,
			"task_checklist":    categoryTasks,
			"task_comment":      categoryCommunication,
			"task_custom_field": categoryTasks,
			"task_dependency":   categoryTasks,
			"task_guest":        categoryAccess,
			"task_link":         categoryTasks,
			"task_tag":          categoryTasks,
			"task_time":         categoryTime,
			"team_guest":        categoryAccess,
			"team_user":         categoryAccess,
			"time_entry":        categoryTime,
			"user_group":        categoryAccess,
			"view":              categoryViews,
			"view_comment":      categoryCommunication,
			"webhook":           categoryWebhooks,
		},
	},
	{
		dir: "data-sources",
		mapping: map[string]string{
			"accessible_custom_fields": categoryAccess,
			"audit_logs":               categoryAccess,
			"authorized_teams":         categoryWorkspace,
			"authorized_user":          categoryWorkspace,
			"bulk_time_in_status":      categoryTime,
			"chat_view_comments":       categoryCommunication,
			"custom_items":             categoryAccess,
			"custom_roles":             categoryAccess,
			"filtered_team_tasks":      categoryTasks,
			"folder":                   categoryFoldersLists,
			"folder_available_fields":  categoryFoldersLists,
			"folder_templates":         categoryFoldersLists,
			"folder_views":             categoryViews,
			"folderless_lists":         categoryFoldersLists,
			"folders":                  categoryFoldersLists,
			"goal":                     categoryGoals,
			"goals":                    categoryGoals,
			"guest":                    categoryAccess,
			"list":                     categoryFoldersLists,
			"list_comments":            categoryCommunication,
			"list_members":             categoryFoldersLists,
			"list_templates":           categoryFoldersLists,
			"list_views":               categoryViews,
			"lists":                    categoryFoldersLists,
			"running_time_entry":       categoryTime,
			"shared_hierarchy":         categoryAccess,
			"space":                    categorySpaces,
			"space_available_fields":   categorySpaces,
			"space_tags":               categorySpaces,
			"space_views":              categoryViews,
			"spaces":                   categorySpaces,
			"task":                     categoryTasks,
			"task_comments":            categoryCommunication,
			"task_members":             categoryTasks,
			"task_templates":           categoryTasks,
			"task_time_in_status":      categoryTime,
			"tasks":                    categoryTasks,
			"team_available_fields":    categoryWorkspace,
			"team_views":               categoryViews,
			"threaded_comments":        categoryCommunication,
			"time_entries":             categoryTime,
			"time_entry":               categoryTime,
			"time_entry_history":       categoryTime,
			"time_entry_tags":          categoryTime,
			"tracked_time":             categoryTime,
			"user":                     categoryAccess,
			"user_groups":              categoryAccess,
			"view":                     categoryViews,
			"view_tasks":               categoryViews,
			"webhooks":                 categoryWebhooks,
			"workspace_plan":           categoryWorkspace,
			"workspace_seats":          categoryWorkspace,
		},
	},
}

// noImportResources post/delete a relationship and have no import support.
var noImportResources = map[string]struct{}{
	"folder_guest":      {},
	"list_guest":        {},
	"list_task":         {},
	"task_custom_field": {},
	"task_dependency":   {},
	"task_guest":        {},
	"task_link":         {},
	"task_tag":          {},
}
