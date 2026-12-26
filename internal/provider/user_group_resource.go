//nolint:goconst
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// newUserGroupResource returns a resource instance for managing user groups.
func newUserGroupResource() resource.Resource {
	return &genericResource{
		name:             "user_group",
		createPath:       "/v2/team/{team_id}/group",
		readPath:         "/v2/group",
		updatePath:       "/v2/group/{group_id}",
		deletePath:       "/v2/group/{group_id}",
		updateMethod:     "put",
		idField:          "group_id",
		readFromList:     true,
		readListRoot:     "groups",
		readListIDField:  "id",
		readQueryParams:  map[string]string{"team_id": "team_id"},
		createBodyFields: []string{"name", "handle", "members"},
		createBodyDefaults: map[string]any{
			"members": map[string]any{"add": []any{}, "rem": []any{}},
		},
		updateBodyFields: []string{"name", "handle", "members"},
		createBodyTransforms: map[string]func(any) any{
			"members": extractAddList,
		},
		readTransforms: map[string]func(any) any{
			"members": listToAddRemObject,
		},
		schemaFunc: userGroupSchema,
	}
}

// userGroupSchema returns the schema for the clickup_user_group resource.
func userGroupSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: resourceDescription("user_group"),
		Attributes: map[string]schema.Attribute{
			"group_id": schema.StringAttribute{
				Computed: true,
			},
			"team_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
			},
			"handle": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"members": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"add": schema.ListAttribute{
						ElementType:         types.Int64Type,
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "User IDs to add to the group.",
					},
					"rem": schema.ListAttribute{
						ElementType:         types.Int64Type,
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "User IDs to remove from the group.",
					},
				},
			},
		},
	}
}
