//nolint:goconst // Terraform attribute names repeated across schemas.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// --- task_guest ---
// POST/DELETE /v2/task/{task_id}/guest/{guest_id}
// newTaskGuestResource returns an association resource for managing guest access to a task.
func newTaskGuestResource() resource.Resource {
	return &associationResource{
		name:       "task_guest",
		createPath: "/v2/task/{task_id}/guest/{guest_id}",
		deletePath: "/v2/task/{task_id}/guest/{guest_id}",
		bodyKeyMap: map[string]string{"permission_level": "permission_level"},
		readPath:   "/v2/task/{task_id}",
		schemaFunc: taskGuestSchema,
	}
}

// taskGuestSchema returns the schema for the clickup_task_guest resource.
func taskGuestSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Grants a guest access to a ClickUp task. The ClickUp API has no guest membership endpoint for a task, so a grant revoked outside Terraform is not detected; only deletion of the task is.",
		Attributes: map[string]schema.Attribute{
			"task_id":  requiresReplaceString(),
			"guest_id": requiresReplaceString(),
			"permission_level": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.OneOf("read", "comment", "edit", "create"),
				},
			},
		},
	}
}

// --- folder_guest ---
// POST/DELETE /v2/folder/{folder_id}/guest/{guest_id}
// newFolderGuestResource returns an association resource for managing guest access to a folder.
func newFolderGuestResource() resource.Resource {
	return &associationResource{
		name:       "folder_guest",
		createPath: "/v2/folder/{folder_id}/guest/{guest_id}",
		deletePath: "/v2/folder/{folder_id}/guest/{guest_id}",
		bodyKeyMap: map[string]string{"permission_level": "permission_level"},
		readPath:   "/v2/folder/{folder_id}",
		schemaFunc: folderGuestSchema,
	}
}

// folderGuestSchema returns the schema for the clickup_folder_guest resource.
func folderGuestSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Grants a guest access to a ClickUp folder. The ClickUp API has no guest membership endpoint for a folder, so a grant revoked outside Terraform is not detected; only deletion of the folder is.",
		Attributes: map[string]schema.Attribute{
			"folder_id": requiresReplaceString(),
			"guest_id":  requiresReplaceString(),
			"permission_level": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.OneOf("read", "comment", "edit", "create"),
				},
			},
		},
	}
}

// --- list_guest ---
// POST/DELETE /v2/list/{list_id}/guest/{guest_id}
// newListGuestResource returns an association resource for managing guest access to a list.
func newListGuestResource() resource.Resource {
	return &associationResource{
		name:       "list_guest",
		createPath: "/v2/list/{list_id}/guest/{guest_id}",
		deletePath: "/v2/list/{list_id}/guest/{guest_id}",
		bodyKeyMap: map[string]string{"permission_level": "permission_level"},
		readPath:   "/v2/list/{list_id}",
		schemaFunc: listGuestSchema,
	}
}

// listGuestSchema returns the schema for the clickup_list_guest resource.
func listGuestSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Grants a guest access to a ClickUp list. The ClickUp API has no guest membership endpoint for a list, so a grant revoked outside Terraform is not detected; only deletion of the list is.",
		Attributes: map[string]schema.Attribute{
			"list_id":  requiresReplaceString(),
			"guest_id": requiresReplaceString(),
			"permission_level": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.OneOf("read", "comment", "edit", "create"),
				},
			},
		},
	}
}
