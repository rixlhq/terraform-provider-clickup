resource "clickup_task_link" "runbook" {
  task_id  = clickup_task.infra_task.task_id
  links_to = "runbook_task_123"
}
