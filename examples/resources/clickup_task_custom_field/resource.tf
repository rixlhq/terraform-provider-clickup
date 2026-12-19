resource "clickup_task_custom_field" "team" {
  task_id  = clickup_task.infra_task.task_id
  field_id = "field_123"
  value    = jsonencode("Platform")
}
