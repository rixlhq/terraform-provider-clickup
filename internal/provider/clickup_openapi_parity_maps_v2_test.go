package provider_test

import "net/http"

const (
	pathV2Comment = "/v2/comment/{comment_id}"
	pathV2List    = "/v2/list/{list_id}"
	pathV2View    = "/v2/view/{view_id}"
)

var (
	clickupV2DataSourceOps = map[string]openAPIOp{
		"clickup_accessible_custom_fields": {http.MethodGet, "/v2/list/{list_id}/field"},
		"clickup_authorized_teams":         {http.MethodGet, "/v2/team"},
		"clickup_authorized_user":          {http.MethodGet, "/v2/user"},
		"clickup_bulk_time_in_status":      {http.MethodGet, "/v2/task/bulk_time_in_status/task_ids"},
		"clickup_chat_view_comments":       {http.MethodGet, "/v2/view/{view_id}/comment"},
		"clickup_custom_items":             {http.MethodGet, "/v2/team/{team_id}/custom_item"},
		"clickup_custom_roles":             {http.MethodGet, "/v2/team/{team_id}/customroles"},
		"clickup_filtered_team_tasks":      {http.MethodGet, "/v2/team/{team_Id}/task"},
		"clickup_folder":                   {http.MethodGet, "/v2/folder/{folder_id}"},
		"clickup_folder_available_fields":  {http.MethodGet, "/v2/folder/{folder_id}/field"},
		"clickup_folder_templates":         {http.MethodGet, "/v2/team/{team_id}/folder_template"},
		"clickup_folder_views":             {http.MethodGet, "/v2/folder/{folder_id}/view"},
		"clickup_folderless_lists":         {http.MethodGet, "/v2/space/{space_id}/list"},
		"clickup_folders":                  {http.MethodGet, "/v2/space/{space_id}/folder"},
		"clickup_goal":                     {http.MethodGet, "/v2/goal/{goal_id}"},
		"clickup_goals":                    {http.MethodGet, "/v2/team/{team_id}/goal"},
		"clickup_guest":                    {http.MethodGet, "/v2/team/{team_id}/guest/{guest_id}"},
		"clickup_list":                     {http.MethodGet, pathV2List},
		"clickup_list_comments":            {http.MethodGet, "/v2/list/{list_id}/comment"},
		"clickup_list_members":             {http.MethodGet, "/v2/list/{list_id}/member"},
		"clickup_list_templates":           {http.MethodGet, "/v2/team/{team_id}/list_template"},
		"clickup_list_views":               {http.MethodGet, "/v2/list/{list_id}/view"},
		"clickup_lists":                    {http.MethodGet, "/v2/folder/{folder_id}/list"},
		"clickup_running_time_entry":       {http.MethodGet, "/v2/team/{team_id}/time_entries/current"},
		"clickup_shared_hierarchy":         {http.MethodGet, "/v2/team/{team_id}/shared"},
		"clickup_space":                    {http.MethodGet, "/v2/space/{space_id}"},
		"clickup_space_available_fields":   {http.MethodGet, "/v2/space/{space_id}/field"},
		"clickup_space_tags":               {http.MethodGet, "/v2/space/{space_id}/tag"},
		"clickup_space_views":              {http.MethodGet, "/v2/space/{space_id}/view"},
		"clickup_spaces":                   {http.MethodGet, "/v2/team/{team_id}/space"},
		"clickup_task":                     {http.MethodGet, "/v2/task/{task_id}"},
		"clickup_task_comments":            {http.MethodGet, "/v2/task/{task_id}/comment"},
		"clickup_task_members":             {http.MethodGet, "/v2/task/{task_id}/member"},
		"clickup_task_templates":           {http.MethodGet, "/v2/team/{team_id}/taskTemplate"},
		"clickup_task_time_in_status":      {http.MethodGet, "/v2/task/{task_id}/time_in_status"},
		"clickup_tasks":                    {http.MethodGet, "/v2/list/{list_id}/task"},
		"clickup_team_available_fields":    {http.MethodGet, "/v2/team/{team_id}/field"},
		"clickup_team_views":               {http.MethodGet, "/v2/team/{team_id}/view"},
		"clickup_threaded_comments":        {http.MethodGet, "/v2/comment/{comment_id}/reply"},
		"clickup_time_entries":             {http.MethodGet, "/v2/team/{team_Id}/time_entries"},
		"clickup_time_entry":               {http.MethodGet, "/v2/team/{team_id}/time_entries/{timer_id}"},
		"clickup_time_entry_history":       {http.MethodGet, "/v2/team/{team_id}/time_entries/{timer_id}/history"},
		"clickup_time_entry_tags":          {http.MethodGet, "/v2/team/{team_id}/time_entries/tags"},
		"clickup_tracked_time":             {http.MethodGet, "/v2/task/{task_id}/time"},
		"clickup_user":                     {http.MethodGet, "/v2/team/{team_id}/user/{user_id}"},
		"clickup_user_groups":              {http.MethodGet, "/v2/group"},
		"clickup_view":                     {http.MethodGet, pathV2View},
		"clickup_view_tasks":               {http.MethodGet, "/v2/view/{view_id}/task"},
		"clickup_webhooks":                 {http.MethodGet, "/v2/team/{team_id}/webhook"},
		"clickup_workspace_plan":           {http.MethodGet, "/v2/team/{team_id}/plan"},
		"clickup_workspace_seats":          {http.MethodGet, "/v2/team/{team_id}/seats"},
	}

	clickupV2ResourceOps = map[string][]openAPIOp{
		"clickup_checklist_item": {
			{http.MethodPost, "/v2/checklist/{checklist_id}/checklist_item"},
			{http.MethodPut, "/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}"},
			{http.MethodDelete, "/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}"},
		},
		"clickup_comment_reply": {
			{http.MethodPost, "/v2/comment/{comment_id}/reply"},
			{http.MethodPut, pathV2Comment},
			{http.MethodDelete, pathV2Comment},
		},
		"clickup_folder": {
			{http.MethodPost, "/v2/space/{space_id}/folder"},
			{http.MethodGet, "/v2/folder/{folder_id}"},
			{http.MethodPut, "/v2/folder/{folder_id}"},
			{http.MethodPut, "/v2/folder/{folder_id}/position"},
			{http.MethodDelete, "/v2/folder/{folder_id}"},
		},
		"clickup_folder_guest": {
			{http.MethodPost, "/v2/folder/{folder_id}/guest/{guest_id}"},
			{http.MethodDelete, "/v2/folder/{folder_id}/guest/{guest_id}"},
		},
		"clickup_folder_view": {
			{http.MethodPost, "/v2/folder/{folder_id}/view"},
			{http.MethodGet, pathV2View},
			{http.MethodPut, pathV2View},
			{http.MethodDelete, pathV2View},
		},
		"clickup_folderless_list": {
			{http.MethodPost, "/v2/space/{space_id}/list"},
			{http.MethodGet, pathV2List},
			{http.MethodPut, pathV2List},
			{http.MethodDelete, pathV2List},
		},
		"clickup_goal": {
			{http.MethodPost, "/v2/team/{team_id}/goal"},
			{http.MethodGet, "/v2/goal/{goal_id}"},
			{http.MethodPut, "/v2/goal/{goal_id}"},
			{http.MethodDelete, "/v2/goal/{goal_id}"},
		},
		"clickup_key_result": {
			{http.MethodPost, "/v2/goal/{goal_id}/key_result"},
			{http.MethodPut, "/v2/key_result/{key_result_id}"},
			{http.MethodDelete, "/v2/key_result/{key_result_id}"},
		},
		"clickup_list": {
			{http.MethodPost, "/v2/folder/{folder_id}/list"},
			{http.MethodGet, pathV2List},
			{http.MethodPut, pathV2List},
			{http.MethodDelete, pathV2List},
		},
		"clickup_list_comment": {
			{http.MethodPost, "/v2/list/{list_id}/comment"},
			{http.MethodGet, "/v2/list/{list_id}/comment"},
			{http.MethodPut, pathV2Comment},
			{http.MethodDelete, pathV2Comment},
		},
		"clickup_list_guest": {
			{http.MethodPost, "/v2/list/{list_id}/guest/{guest_id}"},
			{http.MethodDelete, "/v2/list/{list_id}/guest/{guest_id}"},
		},
		"clickup_list_task": {
			{http.MethodPost, "/v2/list/{list_id}/task/{task_id}"},
			{http.MethodDelete, "/v2/list/{list_id}/task/{task_id}"},
		},
		"clickup_list_view": {
			{http.MethodPost, "/v2/list/{list_id}/view"},
			{http.MethodGet, pathV2View},
			{http.MethodPut, pathV2View},
			{http.MethodDelete, pathV2View},
		},
		"clickup_space": {
			{http.MethodPost, "/v2/team/{team_id}/space"},
			{http.MethodGet, "/v2/space/{space_id}"},
			{http.MethodPut, "/v2/space/{space_id}"},
			{http.MethodDelete, "/v2/space/{space_id}"},
		},
		"clickup_space_tag": {
			{http.MethodPost, "/v2/space/{space_id}/tag"},
			{http.MethodGet, "/v2/space/{space_id}/tag"},
			{http.MethodPut, "/v2/space/{space_id}/tag/{tag_name}"},
			{http.MethodDelete, "/v2/space/{space_id}/tag/{tag_name}"},
		},
		"clickup_space_view": {
			{http.MethodPost, "/v2/space/{space_id}/view"},
			{http.MethodGet, pathV2View},
			{http.MethodPut, pathV2View},
			{http.MethodDelete, pathV2View},
		},
		"clickup_task": {
			{http.MethodPost, "/v2/list/{list_id}/task"},
			{http.MethodGet, "/v2/task/{task_id}"},
			{http.MethodPut, "/v2/task/{task_id}"},
			{http.MethodDelete, "/v2/task/{task_id}"},
		},
		"clickup_task_checklist": {
			{http.MethodPost, "/v2/task/{task_id}/checklist"},
			{http.MethodPut, "/v2/checklist/{checklist_id}"},
			{http.MethodDelete, "/v2/checklist/{checklist_id}"},
		},
		"clickup_task_comment": {
			{http.MethodPost, "/v2/task/{task_id}/comment"},
			{http.MethodGet, "/v2/task/{task_id}/comment"},
			{http.MethodPut, pathV2Comment},
			{http.MethodDelete, pathV2Comment},
		},
		"clickup_task_custom_field": {{http.MethodPost, "/v2/task/{task_id}/field/{field_id}"}, {http.MethodDelete, "/v2/task/{task_id}/field/{field_id}"}},
		"clickup_task_dependency":   {{http.MethodPost, "/v2/task/{task_id}/dependency"}, {http.MethodDelete, "/v2/task/{task_id}/dependency"}},
		"clickup_task_guest":        {{http.MethodPost, "/v2/task/{task_id}/guest/{guest_id}"}, {http.MethodDelete, "/v2/task/{task_id}/guest/{guest_id}"}},
		"clickup_task_link":         {{http.MethodPost, "/v2/task/{task_id}/link/{links_to}"}, {http.MethodDelete, "/v2/task/{task_id}/link/{links_to}"}},
		"clickup_task_tag":          {{http.MethodPost, "/v2/task/{task_id}/tag/{tag_name}"}, {http.MethodDelete, "/v2/task/{task_id}/tag/{tag_name}"}},
		"clickup_task_time": {
			{http.MethodPost, "/v2/task/{task_id}/time"},
			{http.MethodGet, "/v2/task/{task_id}/time"},
			{http.MethodPut, "/v2/task/{task_id}/time/{interval_id}"},
			{http.MethodDelete, "/v2/task/{task_id}/time/{interval_id}"},
		},
		"clickup_team_guest": {
			{http.MethodPost, "/v2/team/{team_id}/guest"},
			{http.MethodGet, "/v2/team/{team_id}/guest/{guest_id}"},
			{http.MethodPut, "/v2/team/{team_id}/guest/{guest_id}"},
			{http.MethodDelete, "/v2/team/{team_id}/guest/{guest_id}"},
		},
		"clickup_team_user": {
			{http.MethodPost, "/v2/team/{team_id}/user"},
			{http.MethodGet, "/v2/team/{team_id}/user/{user_id}"},
			{http.MethodPut, "/v2/team/{team_id}/user/{user_id}"},
			{http.MethodDelete, "/v2/team/{team_id}/user/{user_id}"},
		},
		"clickup_time_entry": {
			{http.MethodPost, "/v2/team/{team_Id}/time_entries"},
			{http.MethodGet, "/v2/team/{team_id}/time_entries/{timer_id}"},
			{http.MethodPut, "/v2/team/{team_id}/time_entries/{timer_id}"},
			{http.MethodDelete, "/v2/team/{team_id}/time_entries/{timer_id}"},
		},
		"clickup_user_group": {
			{http.MethodPost, "/v2/team/{team_id}/group"},
			{http.MethodGet, "/v2/group"},
			{http.MethodPut, "/v2/group/{group_id}"},
			{http.MethodDelete, "/v2/group/{group_id}"},
		},
		"clickup_view": {
			{http.MethodPost, "/v2/team/{team_id}/view"},
			{http.MethodGet, pathV2View},
			{http.MethodPut, pathV2View},
			{http.MethodDelete, pathV2View},
		},
		"clickup_view_comment": {
			{http.MethodPost, "/v2/view/{view_id}/comment"},
			{http.MethodGet, "/v2/view/{view_id}/comment"},
			{http.MethodPut, pathV2Comment},
			{http.MethodDelete, pathV2Comment},
		},
		"clickup_webhook": {
			{http.MethodPost, "/v2/team/{team_id}/webhook"},
			{http.MethodGet, "/v2/team/{team_id}/webhook"},
			{http.MethodPut, "/v2/webhook/{webhook_id}"},
			{http.MethodDelete, "/v2/webhook/{webhook_id}"},
		},
	}

	// excludedV2Operations lists V2 OpenAPI operations not yet exposed as Terraform resources/data sources.
	excludedV2Operations = map[openAPIOp]string{
		{http.MethodPost, "/v2/oauth/token"}:                                    "OAuth token exchange endpoint; provider uses API token auth",
		{http.MethodPost, "/v2/space/{space_id}/folder_template/{template_id}"}: "imperative template instantiation action",
		{http.MethodPost, "/v2/folder/{folder_id}/list_template/{template_id}"}: "imperative template instantiation action",
		{http.MethodPost, "/v2/space/{space_id}/list_template/{template_id}"}:   "imperative template instantiation action",
		{http.MethodPost, "/v2/list/{list_id}/taskTemplate/{template_id}"}:      "imperative template instantiation action",
		{http.MethodPost, "/v2/task/{task_id}/attachment"}:                      "multipart file upload; not yet modeled as a resource",
		{http.MethodPost, "/v2/task/{task_id}/merge"}:                           "destructive imperative merge action",
		{http.MethodPost, "/v2/team/{team_Id}/time_entries/start"}:              "imperative live timer start action",
		{http.MethodPost, "/v2/team/{team_id}/time_entries/stop"}:               "imperative live timer stop action",
		{http.MethodPost, "/v2/team/{team_id}/time_entries/tags"}:               "bulk tag assignment; handled via clickup_time_entry.tags",
		{http.MethodPut, "/v2/team/{team_id}/time_entries/tags"}:                "standalone tag rename; not yet implemented",
		{http.MethodDelete, "/v2/team/{team_id}/time_entries/tags"}:             "bulk tag removal; handled via clickup_time_entry.tags",
	}
)
