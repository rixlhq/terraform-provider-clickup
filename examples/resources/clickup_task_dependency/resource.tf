resource "clickup_task_dependency" "deploy_after_review" {
  task_id       = clickup_task.infra_task.task_id
  depends_on_id = "waiting_for_task_123"
}
