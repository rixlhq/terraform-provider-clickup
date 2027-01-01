package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-clickup/internal/clickupclient"
	"github.com/rixlhq/terraform-provider-clickup/internal/provider/clickupcommon"
)

const (
	linksToAttr = "links_to"
	taskIDAttr  = "task_id"
)

// updateTaskLink moves the task link from the prior to the planned links_to.
// The task update endpoint does not accept links_to. Links are checked first
// because an import or an interrupted update may leave them already changed.
func (r *genericResource) updateTaskLink(ctx context.Context, id string, state, plan tftypes.Value, removed bool) error {
	have, want := stringAt(state, linksToAttr), stringAt(plan, linksToAttr)
	if have == want || (want == "" && !removed) {
		return nil
	}

	base := "/v2/task/" + url.PathEscape(id)
	raw, err := r.client.Get(ctx, base, nil)
	if err != nil {
		return fmt.Errorf("read task links: %w", err)
	}
	decoded, err := clickupcommon.DecodeJSONResponse(raw)
	if err != nil {
		return fmt.Errorf("read task links: %w", err)
	}
	task, _ := decoded.(map[string]any)
	_, known := objectList(task, "linked_tasks", "task_id", "link_id")
	linked := func(to string) bool {
		return !taskLinkRemoved(task, map[string]string{taskIDAttr: id, linksToAttr: to})
	}

	if want != "" && (!known || !linked(want)) {
		if _, err := r.client.Post(ctx, base+"/link/"+url.PathEscape(want), []byte("{}")); err != nil {
			return fmt.Errorf("link task %s: %w", want, err)
		}
	}
	if have != "" && linked(have) {
		if _, err := r.client.Delete(ctx, base+"/link/"+url.PathEscape(have)); err != nil && !clickupclient.IsNotFound(err) {
			return fmt.Errorf("unlink task %s: %w", have, err)
		}
	}
	return nil
}

// stringAt returns the string attribute, or "" when it is null or unknown.
func stringAt(v tftypes.Value, name string) string {
	attr, ok := attrAt(v, name)
	if !ok {
		return ""
	}
	s, err := valueAsString(attr)
	if err != nil {
		return ""
	}
	return s
}
