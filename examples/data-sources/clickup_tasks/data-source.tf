data "clickup_tasks" "example" {
  list_id  = 123456
  archived = false
  page     = 0
}

output "task_ids" {
  value = [for task in data.clickup_tasks.example.tasks : task.id]
}
