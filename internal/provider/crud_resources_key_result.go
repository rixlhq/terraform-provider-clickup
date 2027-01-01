package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// --- key_result ---
// POST /v2/goal/{goal_id}/key_result (create)
// PUT  /v2/key_result/{key_result_id} (update)
// DELETE /v2/key_result/{key_result_id} (delete)
// newKeyResultResource returns a resource instance for managing key results.
func newKeyResultResource() resource.Resource {
	return &genericResource{
		name:               "key_result",
		createPath:         "/v2/goal/{goal_id}/key_result",
		readPath:           "/v2/goal/{goal_id}",
		updatePath:         "/v2/key_result/{key_result_id}",
		deletePath:         "/v2/key_result/{key_result_id}",
		updateMethod:       "put",
		createBodyFields:   []string{"name", "owners", "type", "steps_start", "steps_end", "unit", "task_ids", "list_ids"},
		updateBodyFields:   []string{"steps_current", "note"},
		idField:            "key_result_id",
		readFromList:       true,
		readListRoot:       "goal.key_results",
		readListIDField:    "id",
		createResponseRoot: "key_result",
		readTransforms: map[string]func(any) any{
			"owners": userObjectsToIntList,
		},
		schemaFunc: keyResultSchema,
	}
}

// keyResultSchema returns the schema for the clickup_key_result resource.
func keyResultSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a key result on a ClickUp goal.",
		Attributes: map[string]schema.Attribute{
			"key_result_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"goal_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"type": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("number", "currency", "boolean", "percentage", "automatic"),
				},
			},
			"owners": schema.ListAttribute{
				ElementType:   types.Int64Type,
				Required:      true,
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"steps_start": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"steps_end": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"steps_current": schema.Int64Attribute{
				Optional: true,
				Computed: true,
			},
			"unit": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"task_ids": schema.ListAttribute{
				ElementType:   types.StringType,
				Optional:      true,
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"list_ids": schema.ListAttribute{
				ElementType:   types.StringType,
				Optional:      true,
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"note": schema.StringAttribute{
				Optional: true,
			},
		},
	}
}

// --- task_time (tracked time interval on a task) ---
// POST /v2/task/{task_id}/time (create)
// GET  /v2/task/{task_id}/time (read — traverses data[].intervals[])
// PUT  /v2/task/{task_id}/time/{interval_id} (update)
// DELETE /v2/task/{task_id}/time/{interval_id} (delete)
// newTaskTimeResource returns a resource instance for managing tracked task time intervals.
func newTaskTimeResource() resource.Resource {
	return &genericResource{
		name:                "task_time",
		createPath:          "/v2/task/{task_id}/time",
		readPath:            "/v2/task/{task_id}/time",
		updatePath:          "/v2/task/{task_id}/time/{interval_id}",
		deletePath:          "/v2/task/{task_id}/time/{interval_id}",
		updateMethod:        "put",
		createBodyFields:    []string{"start", "end", "time"},
		updateBodyFields:    []string{"start", "end", "time"},
		idField:             "interval_id",
		readFromList:        true,
		readListRoot:        "data",
		readListNestedField: "intervals",
		readListIDField:     "id",
		schemaFunc:          taskTimeSchema,
	}
}

// taskTimeSchema returns the schema for the clickup_task_time resource.
func taskTimeSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages tracked time on a ClickUp task.",
		Attributes: map[string]schema.Attribute{
			"interval_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"task_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"start": schema.Int64Attribute{
				Required: true,
			},
			"end": schema.Int64Attribute{
				Required: true,
			},
			"time": schema.Int64Attribute{
				Required: true,
			},
		},
	}
}
