resource "clickup_list_task" "rollover" {
  list_id = "901234567"
  task_id = clickup_task.infra_task.task_id
}
