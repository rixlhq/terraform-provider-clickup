resource "clickup_task_guest" "reviewer" {
  task_id          = clickup_task.infra_task.task_id
  guest_id         = "guest_123"
  permission_level = "read"
}
