resource "clickup_webhook" "task_alerts" {
  team_id  = 123456
  endpoint = "https://hooks.example.com/clickup"
  events   = ["taskCreated", "taskUpdated", "taskDeleted"]
  space_id = clickup_space.engineering.id
}
