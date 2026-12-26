package provider_test

import "net/http"

const (
	exclV3AI          = "V3 AI skills & credit usage; not yet implemented"
	exclV3ACLs        = "V3 ACLs; not yet implemented"
	exclV3Attachments = "V3 attachments; not yet implemented"
	exclV3Chat        = "V3 chat endpoint; not yet implemented"
	exclV3Comments    = "V3 comment subtypes; not yet implemented"
	exclV3Docs        = "V3 docs; not yet implemented"
	exclV3OIDC        = "OIDC identity endpoint; not a Terraform resource"
	exclV3People      = "V3 people fields; not yet implemented"
	exclV3Priorities  = "V3 personal priorities; not yet implemented"
	exclV3Tasks       = "V3 task endpoint; not yet implemented"
	exclV3TimeEst     = "V3 time estimates by user; not yet implemented"
)

var (
	clickupV3DataSourceOps = map[string]openAPIOp{
		"clickup_audit_logs": {http.MethodPost, "/api/v3/workspaces/{workspace_id}/auditlogs"},
	}

	clickupV3ResourceOps = map[string][]openAPIOp{
		"clickup_chat_channel": {
			{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels"},
			{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}"},
			{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}"},
			{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}"},
		},
	}

	// excludedV3Operations lists V3 OpenAPI operations not yet exposed as Terraform resources/data sources.
	excludedV3Operations = map[openAPIOp]string{
		{http.MethodGet, "/api/v3/users/userinfo"}:                                                               exclV3OIDC,
		{http.MethodPost, "/api/v3/users/userinfo"}:                                                              exclV3OIDC,
		{http.MethodGet, "/api/v3/utils/oidc/jwks"}:                                                              exclV3OIDC,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/ai/skills"}:                                          exclV3AI,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/ai/skills"}:                                         exclV3AI,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}"}:                            exclV3AI,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}"}:                               exclV3AI,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}"}:                             exclV3AI,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/ai_credit_usage"}:                                    exclV3AI,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/ai_credit_usage/rows"}:                               exclV3AI,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/attachments/{attachment_id}"}:                     exclV3Attachments,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments"}:              exclV3Attachments,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments"}:             exclV3Attachments,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels"}:                                      exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels/direct_message"}:                      exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels/location"}:                            exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers"}:               exclV3Chat,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}"}:  exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}"}:    exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members"}:                 exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages"}:                exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages"}:               exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages"}:      exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages"}:     exclV3Chat,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}"}:                      exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}"}:                         exclV3Chat,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}"}:                       exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions"}:               exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions"}:              exclV3Chat,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction}"}: exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies"}:                 exclV3Chat,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies"}:                exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users"}:            exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages"}:                            exclV3Chat,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}"}:  exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}"}:     exclV3Chat,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}"}:   exclV3Chat,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes"}:             exclV3Comments,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/docs"}:                                               exclV3Docs,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/docs"}:                                              exclV3Docs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}"}:                                      exclV3Docs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing"}:                         exclV3Docs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages"}:                                exclV3Docs,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages"}:                               exclV3Docs,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}"}:                   exclV3Docs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}"}:                      exclV3Docs,
		{http.MethodPut, "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}"}:                      exclV3Docs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/people_fields"}:                                      exclV3People,
		{http.MethodPost, "/api/v3/workspaces/{workspace_id}/users/people_field_values/search"}:                  exclV3People,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values"}:                exclV3People,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values"}:              exclV3People,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities"}:                exclV3Priorities,
		{http.MethodDelete, "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}"}:   exclV3Priorities,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}"}:    exclV3Priorities,
		{http.MethodPut, "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}"}:      exclV3Priorities,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers"}:                     exclV3Tasks,
		{http.MethodPut, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id}"}:                exclV3Tasks,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists"}:                              exclV3Tasks,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates"}:                    exclV3Tasks,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags"}:                               exclV3Tasks,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user"}:             exclV3TimeEst,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user"}:           exclV3TimeEst,
		{http.MethodPut, "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user"}:             exclV3TimeEst,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls"}:                     exclV3ACLs,
		{http.MethodPatch, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls"}:                   exclV3ACLs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective"}:           exclV3ACLs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries"}:   exclV3ACLs,
		{http.MethodGet, "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries"}:             exclV3ACLs,
	}
)
