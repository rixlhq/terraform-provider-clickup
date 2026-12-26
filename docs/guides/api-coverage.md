---
page_title: "API Coverage - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  Complete mapping of ClickUp API V2 and V3 endpoints to Terraform Provider for ClickUp resources and data sources.
---

# API Coverage

The Terraform Provider for ClickUp covers **33 resources** and **52 data sources** across the ClickUp Public API V2 and the typed ClickUp Public API V3.

- **V2 client**: dynamic REST client used by most resources and data sources (base URL default `https://api.clickup.com/api`).
- **V3 client**: generated, strictly typed client used by `clickup_chat_channel` and `clickup_audit_logs` (base URL default `https://api.clickup.com/`).

To list ClickUp API endpoints that are not yet implemented, generate the prepared spec and generator config from the repository root with `mise run generate`, then run:

```sh
python3 tools/audit_coverage.py ClickUp_PUBLIC_API_V2.prepared.json generator_config.yml
```

---

## Workspace & Teams

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_authorized_teams` | Data source | `GET /v2/team` |
| `clickup_authorized_user` | Data source | `GET /v2/user` |
| `clickup_team_views` | Data source | `GET /v2/team/{team_id}/view` |
| `clickup_team_available_fields` | Data source | `GET /v2/team/{team_id}/field` |
| `clickup_workspace_plan` | Data source | `GET /v2/team/{team_id}/plan` |
| `clickup_workspace_seats` | Data source | `GET /v2/team/{team_id}/seats` |

## Spaces

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_space` | Resource | `POST /v2/team/{team_id}/space`, `GET`/`PUT`/`DELETE /v2/space/{space_id}` |
| `clickup_space_tag` | Resource | `POST /v2/space/{space_id}/tag`, `PUT`/`DELETE /v2/space/{space_id}/tag/{tag_name}` |
| `clickup_space` | Data source | `GET /v2/space/{space_id}` |
| `clickup_spaces` | Data source | `GET /v2/team/{team_id}/space` |
| `clickup_space_tags` | Data source | `GET /v2/space/{space_id}/tag` |
| `clickup_space_available_fields` | Data source | `GET /v2/space/{space_id}/field` |

## Folders & Lists

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_folder` | Resource | `POST /v2/space/{space_id}/folder`, `GET`/`PUT`/`DELETE /v2/folder/{folder_id}`, `PUT /v2/folder/{folder_id}/position` |
| `clickup_list` | Resource | `POST /v2/folder/{folder_id}/list`, `GET`/`PUT`/`DELETE /v2/list/{list_id}` |
| `clickup_folderless_list` | Resource | `POST /v2/space/{space_id}/list`, `GET`/`PUT`/`DELETE /v2/list/{list_id}` |
| `clickup_list_task` | Resource | `POST`/`DELETE /v2/list/{list_id}/task/{task_id}` |
| `clickup_folder` | Data source | `GET /v2/folder/{folder_id}` |
| `clickup_folders` | Data source | `GET /v2/space/{space_id}/folder` |
| `clickup_folder_available_fields` | Data source | `GET /v2/folder/{folder_id}/field` |
| `clickup_folder_templates` | Data source | `GET /v2/team/{team_id}/folder_template` |
| `clickup_folderless_lists` | Data source | `GET /v2/space/{space_id}/list` |
| `clickup_list` | Data source | `GET /v2/list/{list_id}` |
| `clickup_lists` | Data source | `GET /v2/folder/{folder_id}/list` |
| `clickup_list_templates` | Data source | `GET /v2/team/{team_id}/list_template` |
| `clickup_list_members` | Data source | `GET /v2/list/{list_id}/member` |

## Views

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_view` | Resource | `POST /v2/team/{team_id}/view`, `GET`/`PUT`/`DELETE /v2/view/{view_id}` |
| `clickup_folder_view` | Resource | `POST /v2/folder/{folder_id}/view`, `GET`/`PUT`/`DELETE /v2/view/{view_id}` |
| `clickup_list_view` | Resource | `POST /v2/list/{list_id}/view`, `GET`/`PUT`/`DELETE /v2/view/{view_id}` |
| `clickup_space_view` | Resource | `POST /v2/space/{space_id}/view`, `GET`/`PUT`/`DELETE /v2/view/{view_id}` |
| `clickup_view` | Data source | `GET /v2/view/{view_id}` |
| `clickup_view_tasks` | Data source | `GET /v2/view/{view_id}/task` |
| `clickup_folder_views` | Data source | `GET /v2/folder/{folder_id}/view` |
| `clickup_list_views` | Data source | `GET /v2/list/{list_id}/view` |
| `clickup_space_views` | Data source | `GET /v2/space/{space_id}/view` |
| `clickup_team_views` | Data source | `GET /v2/team/{team_id}/view` |

## Tasks

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_task` | Resource | `POST /v2/list/{list_id}/task`, `GET`/`PUT`/`DELETE /v2/task/{task_id}` |
| `clickup_task_checklist` | Resource | `POST /v2/task/{task_id}/checklist`, `PUT`/`DELETE /v2/checklist/{checklist_id}` |
| `clickup_checklist_item` | Resource | `POST`/`PUT`/`DELETE /v2/checklist/{checklist_id}/checklist_item` |
| `clickup_task_tag` | Resource | `POST`/`DELETE /v2/task/{task_id}/tag/{tag_name}` |
| `clickup_task_dependency` | Resource | `POST`/`DELETE /v2/task/{task_id}/dependency` |
| `clickup_task_custom_field` | Resource | `POST`/`DELETE /v2/task/{task_id}/field/{field_id}` |
| `clickup_task_link` | Resource | `POST`/`DELETE /v2/task/{task_id}/link/{links_to}` |
| `clickup_task` | Data source | `GET /v2/task/{task_id}` |
| `clickup_tasks` | Data source | `GET /v2/list/{list_id}/task` |
| `clickup_task_templates` | Data source | `GET /v2/team/{team_id}/taskTemplate` |
| `clickup_task_members` | Data source | `GET /v2/task/{task_id}/member` |
| `clickup_filtered_team_tasks` | Data source | `GET /v2/team/{team_id}/task` |

## Communication

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_chat_channel` | Resource | V3 `POST`/`PATCH`/`DELETE /api/v3/workspaces/{workspace_id}/chat/channels...` |
| `clickup_task_comment` | Resource | `POST /v2/task/{task_id}/comment`, `PUT`/`DELETE /v2/comment/{comment_id}` |
| `clickup_list_comment` | Resource | `POST /v2/list/{list_id}/comment`, `PUT`/`DELETE /v2/comment/{comment_id}` |
| `clickup_view_comment` | Resource | `POST /v2/view/{view_id}/comment`, `PUT`/`DELETE /v2/comment/{comment_id}` |
| `clickup_comment_reply` | Resource | `POST /v2/comment/{parent_comment_id}/reply`, `PUT`/`DELETE /v2/comment/{comment_id}` |
| `clickup_chat_view_comments` | Data source | `GET /v2/view/{view_id}/comment` |
| `clickup_task_comments` | Data source | `GET /v2/task/{task_id}/comment` |
| `clickup_list_comments` | Data source | `GET /v2/list/{list_id}/comment` |
| `clickup_threaded_comments` | Data source | `GET /v2/comment/{comment_id}/reply` |

## Webhooks

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_webhook` | Resource | `POST`/`GET /v2/team/{team_id}/webhook`, `PUT`/`DELETE /v2/webhook/{webhook_id}` |
| `clickup_webhooks` | Data source | `GET /v2/team/{team_id}/webhook` |

## Goals & OKRs

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_goal` | Resource | `POST /v2/team/{team_id}/goal`, `GET`/`PUT`/`DELETE /v2/goal/{goal_id}` |
| `clickup_key_result` | Resource | `POST /v2/goal/{goal_id}/key_result`, `PUT`/`DELETE /v2/key_result/{key_result_id}` |
| `clickup_goal` | Data source | `GET /v2/goal/{goal_id}` |
| `clickup_goals` | Data source | `GET /v2/team/{team_id}/goal` |

## Time Tracking

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_time_entry` | Resource | `POST /v2/team/{team_id}/time_entries`, `GET`/`PUT`/`DELETE /v2/team/{team_id}/time_entries/{timer_id}` |
| `clickup_task_time` | Resource | `POST`/`GET /v2/task/{task_id}/time`, `PUT`/`DELETE /v2/task/{task_id}/time/{interval_id}` |
| `clickup_time_entry` | Data source | `GET /v2/team/{team_id}/time_entries/{timer_id}` |
| `clickup_time_entries` | Data source | `GET /v2/team/{team_id}/time_entries` |
| `clickup_running_time_entry` | Data source | `GET /v2/team/{team_id}/time_entries/current` |
| `clickup_time_entry_tags` | Data source | `GET /v2/team/{team_id}/time_entries/tags` |
| `clickup_time_entry_history` | Data source | `GET /v2/team/{team_id}/time_entries/{timer_id}/history` |
| `clickup_tracked_time` | Data source | `GET /v2/task/{task_id}/time` |
| `clickup_bulk_time_in_status` | Data source | `GET /v2/task/bulk_time_in_status/task_ids` |
| `clickup_task_time_in_status` | Data source | `GET /v2/task/{task_id}/time_in_status` |

## Access & Governance

| Provider object | Type | Endpoint(s) |
| :--- | :--- | :--- |
| `clickup_task_guest` | Resource | `POST`/`DELETE /v2/task/{task_id}/guest/{guest_id}` |
| `clickup_folder_guest` | Resource | `POST`/`DELETE /v2/folder/{folder_id}/guest/{guest_id}` |
| `clickup_list_guest` | Resource | `POST`/`DELETE /v2/list/{list_id}/guest/{guest_id}` |
| `clickup_team_user` | Resource | `POST /v2/team/{team_id}/user`, `GET`/`DELETE /v2/team/{team_id}/user/{user_id}` |
| `clickup_team_guest` | Resource | `POST /v2/team/{team_id}/guest`, `GET`/`DELETE /v2/team/{team_id}/guest/{guest_id}` |
| `clickup_user_group` | Resource | `POST /v2/team/{team_id}/group`, `GET /v2/group`, `PUT`/`DELETE /v2/group/{group_id}` |
| `clickup_guest` | Data source | `GET /v2/team/{team_id}/guest/{guest_id}` |
| `clickup_user` | Data source | `GET /v2/team/{team_id}/user/{user_id}` |
| `clickup_user_groups` | Data source | `GET /v2/group` |
| `clickup_custom_roles` | Data source | `GET /v2/team/{team_id}/customroles` |
| `clickup_custom_items` | Data source | `GET /v2/team/{team_id}/custom_item` |
| `clickup_audit_logs` | Data source | V3 `POST /api/v3/workspaces/{workspace_id}/auditlogs` |
| `clickup_shared_hierarchy` | Data source | `GET /v2/team/{team_id}/shared` |
| `clickup_accessible_custom_fields` | Data source | `GET /v2/list/{list_id}/field` |

---

## Notes

- Association resources (`clickup_task_tag`, `clickup_task_dependency`, `clickup_task_custom_field`, `clickup_task_link`, `clickup_task_guest`, `clickup_folder_guest`, `clickup_list_guest`, `clickup_list_task`) are POST/DELETE only and do not support `terraform import`.
- Several data sources return the raw JSON response in a `result` attribute; use `jsondecode()` in HCL to access fields.
- See [Importing Existing Resources](importing-existing-resources.md) for supported import ID formats.
- See [Managing Views](managing-views.md), [Goals and OKRs](goals-and-okrs.md), and [Time Tracking](time-tracking.md) for complete configuration guides.
