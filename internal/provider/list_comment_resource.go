//nolint:goconst
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// newListCommentResource returns a resource instance for managing list comments.
func newListCommentResource() resource.Resource {
	return &genericResource{
		name:             "list_comment",
		createPath:       "/v2/list/{list_id}/comment",
		readPath:         "/v2/list/{list_id}/comment",
		updatePath:       "/v2/comment/{comment_id}",
		deletePath:       "/v2/comment/{comment_id}",
		updateMethod:     "put",
		idField:          "comment_id",
		readFromList:     true,
		readListRoot:     "comments",
		readListIDField:  "id",
		createBodyFields: []string{"comment_text", "assignee", "notify_all"},
		updateBodyFields: []string{"comment_text", "assignee", "group_assignee", "resolved"},
		createBodyDefaults: map[string]any{
			"notify_all": false,
		},
		readTransforms: map[string]func(any) any{
			"assignee": objectFieldToInt,
		},
		schemaFunc: listCommentSchema,
	}
}

// listCommentSchema returns the schema for the clickup_list_comment resource.
func listCommentSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: resourceDescription("list_comment"),
		Attributes: map[string]schema.Attribute{
			"comment_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"list_id": schema.StringAttribute{
				Required: true,
			},
			"comment_text": schema.StringAttribute{
				Required: true,
			},
			"assignee": schema.Int64Attribute{
				Optional: true,
				Computed: true,
			},
			"group_assignee": schema.Int64Attribute{
				Optional: true,
				Computed: true,
			},
			"notify_all": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"resolved": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"date": schema.Int64Attribute{
				Computed: true,
			},
		},
	}
}
