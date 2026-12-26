//nolint:goconst
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// newViewCommentResource returns a resource instance for managing view comments.
func newViewCommentResource() resource.Resource {
	return &genericResource{
		name:             "view_comment",
		createPath:       "/v2/view/{view_id}/comment",
		readPath:         "/v2/view/{view_id}/comment",
		updatePath:       "/v2/comment/{comment_id}",
		deletePath:       "/v2/comment/{comment_id}",
		updateMethod:     "put",
		idField:          "comment_id",
		readFromList:     true,
		readListRoot:     "comments",
		readListIDField:  "id",
		createBodyFields: []string{"comment_text", "notify_all"},
		updateBodyFields: []string{"comment_text", "assignee", "group_assignee", "resolved"},
		createBodyDefaults: map[string]any{
			"notify_all": false,
		},
		readTransforms: map[string]func(any) any{
			"assignee": objectFieldToInt,
		},
		schemaFunc: viewCommentSchema,
	}
}

// viewCommentSchema returns the schema for the clickup_view_comment resource.
func viewCommentSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: resourceDescription("view_comment"),
		Attributes: map[string]schema.Attribute{
			"comment_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"view_id": schema.StringAttribute{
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
