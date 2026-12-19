resource "clickup_task_checklist" "deploy" {
  task_id = clickup_task.infra_task.task_id
  name    = "Deployment checklist"
}
