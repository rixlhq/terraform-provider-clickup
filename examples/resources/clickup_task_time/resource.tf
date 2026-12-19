resource "clickup_task_time" "infra_work" {
  task_id = clickup_task.infra_task.task_id
  start   = 1735689600000
  end     = 1735693200000
  time    = 3600000
}
