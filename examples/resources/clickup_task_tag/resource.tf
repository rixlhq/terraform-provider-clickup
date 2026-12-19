resource "clickup_task_tag" "urgent" {
  task_id  = clickup_task.infra_task.task_id
  tag_name = "urgent"
}
