package provider

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

var errWebhookNotFound = errors.New("webhook not found in list")

// buildCreateBody constructs the JSON payload for creating a ClickUp webhook.
func (r *webhookResource) buildCreateBody(ctx context.Context, data webhookResourceModel) ([]byte, error) {
	body := map[string]any{
		"endpoint": data.Endpoint.ValueString(),
		"events":   r.eventsAsStrings(ctx, data.Events),
	}

	if !data.SpaceId.IsNull() && !data.SpaceId.IsUnknown() {
		body["space_id"] = parseIntString(data.SpaceId.ValueString())
	}
	if !data.FolderId.IsNull() && !data.FolderId.IsUnknown() {
		body["folder_id"] = parseIntString(data.FolderId.ValueString())
	}
	if !data.ListId.IsNull() && !data.ListId.IsUnknown() {
		body["list_id"] = parseIntString(data.ListId.ValueString())
	}
	if !data.TaskId.IsNull() && !data.TaskId.IsUnknown() {
		body["task_id"] = data.TaskId.ValueString()
	}

	return json.Marshal(body)
}

// buildUpdateBody constructs the JSON payload for updating an existing webhook.
func (r *webhookResource) buildUpdateBody(ctx context.Context, data webhookResourceModel) ([]byte, error) {
	// The ClickUp spec documents update "events" as a single string value.
	// Send a comma-separated string if multiple events are configured.
	events := r.eventsAsStrings(ctx, data.Events)
	eventsStr := "*"
	if len(events) > 0 {
		eventsStr = strings.Join(events, ",")
	}
	status := data.Status.ValueString()
	if status == "" {
		status = "active"
	}
	body := map[string]any{
		"endpoint": data.Endpoint.ValueString(),
		"events":   eventsStr,
		statusKey:  status,
	}
	return json.Marshal(body)
}

// eventsAsStrings extracts a string slice from a Terraform list of strings.
func (r *webhookResource) eventsAsStrings(_ context.Context, events types.List) []string {
	if events.IsNull() || events.IsUnknown() {
		return nil
	}
	var out []string
	for _, v := range events.Elements() {
		if s, ok := v.(types.String); ok {
			out = append(out, s.ValueString())
		}
	}
	return out
}

// refresh queries the ClickUp API to update the webhook model in place.
func (r *webhookResource) refresh(ctx context.Context, data *webhookResourceModel, diags *diag.Diagnostics) bool {
	webhook, err := r.getWebhook(ctx, data.TeamId.ValueInt64(), data.WebhookId.ValueString())
	if err != nil {
		if errors.Is(err, errWebhookNotFound) {
			data.WebhookId = types.StringNull()
			return false
		}
		diags.AddError("ClickUp API Error", err.Error())
		return false
	}
	r.mapWebhookToModel(ctx, webhook, data)
	return true
}

// getWebhook fetches all team webhooks and finds the matching webhook ID.
func (r *webhookResource) getWebhook(ctx context.Context, teamID int64, webhookID string) (map[string]any, error) {
	path := "/v2/team/" + strconv.FormatInt(teamID, 10) + "/webhook"
	raw, err := r.client.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	jv, err := clickupcommon.DecodeJSONResponse(raw)
	if err != nil {
		return nil, err
	}
	root, ok := jv.(map[string]any)
	if !ok {
		return nil, errors.New("webhook list response is not an object")
	}
	items, ok := root["webhooks"].([]any)
	if !ok {
		return nil, errors.New("webhook list response did not contain webhooks array")
	}
	for _, item := range items {
		wh, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if s, ok := wh["id"].(string); ok && s == webhookID {
			return wh, nil
		}
		if n, ok := wh["id"].(json.Number); ok && n.String() == webhookID {
			return wh, nil
		}
	}
	return nil, errWebhookNotFound
}

// mapWebhookToModel maps raw webhook JSON fields into the Terraform model.
func (r *webhookResource) mapWebhookToModel(ctx context.Context, wh map[string]any, data *webhookResourceModel) {
	data.WebhookId = stringOrNull(wh["id"])
	data.ClientId = stringOrNull(wh["client_id"])
	data.Endpoint = stringOrNull(wh["endpoint"])
	data.Health = jsonOrNull(wh["health"])
	if h, ok := wh["health"].(map[string]any); ok {
		data.HealthStatus = stringOrNull(h["status"])
	} else {
		data.HealthStatus = types.StringNull()
	}
	// Keep a known secret when the response omits it.
	if secret, ok := wh["secret"].(string); ok && secret != "" {
		data.Secret = types.StringValue(secret)
	} else if data.Secret.IsUnknown() {
		data.Secret = types.StringNull()
	}
	data.Status = stringOrNull(wh["status"])
	data.TaskId = stringOrNull(wh["task_id"])
	data.UserId = int64OrNull(wh["userid"])
	data.TeamId = int64OrNull(wh["team_id"])
	data.SpaceId = stringOrNull(wh["space_id"])
	data.FolderId = stringOrNull(wh["folder_id"])
	data.ListId = stringOrNull(wh["list_id"])

	if events, ok := wh["events"].([]any); ok {
		data.Events = listValueFromStrings(ctx, events)
	} else if s, ok := wh["events"].(string); ok {
		data.Events = listValueFromStrings(ctx, []any{s})
	} else {
		data.Events = types.ListNull(types.StringType)
	}
}

// resolveFromCreate replaces every unknown computed attribute with the value
// from the webhook object in the create response, or null when it has none.
func (r *webhookResource) resolveFromCreate(ctx context.Context, raw []byte, data *webhookResourceModel) {
	var wh map[string]any
	if jv, err := clickupcommon.DecodeJSONResponse(raw); err == nil {
		if root, ok := jv.(map[string]any); ok {
			wh, _ = root["webhook"].(map[string]any)
		}
	}
	created := *data
	r.mapWebhookToModel(ctx, wh, &created)

	for _, attr := range []struct{ dst, src *types.String }{
		{&data.Status, &created.Status},
		{&data.ClientId, &created.ClientId},
		{&data.Health, &created.Health},
		{&data.HealthStatus, &created.HealthStatus},
		{&data.Secret, &created.Secret},
	} {
		if attr.dst.IsUnknown() {
			*attr.dst = *attr.src
		}
	}
	if data.UserId.IsUnknown() {
		data.UserId = created.UserId
	}
}
