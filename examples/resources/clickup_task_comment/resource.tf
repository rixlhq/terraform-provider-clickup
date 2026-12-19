resource "clickup_task_comment" "note" {
  task_id      = clickup_task.infra_task.task_id
  comment_text = "Terraform plan reviewed and approved."
  notify_all   = true
}
