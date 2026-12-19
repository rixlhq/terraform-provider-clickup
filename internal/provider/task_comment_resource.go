//nolint:goconst
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// newTaskCommentResource returns a resource instance for managing task comments.
// newTaskCommentResource returns a resource instance for managing task comments.
// newTaskCommentResource returns a resource instance for managing task comments.
func newTaskCommentResource() resource.Resource {
	return &genericResource{
		name:             "task_comment",
		createPath:       "/v2/task/{task_id}/comment",
		readPath:         "/v2/task/{task_id}/comment",
		updatePath:       "/v2/comment/{comment_id}",
		deletePath:       "/v2/comment/{comment_id}",
		updateMethod:     "put",
		idField:          "comment_id",
		readFromList:     true,
		readListRoot:     "comments",
		readListIDField:  "id",
		createBodyFields: []string{"comment_text", "comment_markdown", "assignee", "group_assignee", "notify_all"},
		updateBodyFields: []string{"comment_text", "resolved"},
		createBodyDefaults: map[string]any{
			"notify_all": false,
		},
		readTransforms: map[string]func(any) any{
			"assignee": objectFieldToInt,
		},
		schemaFunc: taskCommentSchema,
	}
}

// taskCommentSchema returns the schema for the clickup_task_comment resource.
// taskCommentSchema returns the schema for the clickup_task_comment resource.
// taskCommentSchema returns the schema for the clickup_task_comment resource.
func taskCommentSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: resourceDescription("task_comment"),
		Attributes: map[string]schema.Attribute{
			"comment_id": schema.StringAttribute{
				Computed: true,
			},
			"task_id": schema.StringAttribute{
				Required: true,
			},
			"comment_text": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The plain-text content of the comment. Provide either `comment_text` or `comment_markdown`, not both.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("comment_markdown")),
				},
			},
			"comment_markdown": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The Markdown content of the comment, converted to rich text formatting. Provide either `comment_text` or `comment_markdown`, not both. Changing this recreates the comment.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("comment_text")),
				},
			},
			"assignee": schema.Int64Attribute{
				Optional: true,
				Computed: true,
			},
			"group_assignee": schema.StringAttribute{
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
