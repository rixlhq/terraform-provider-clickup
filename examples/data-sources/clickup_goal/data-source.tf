data "clickup_goal" "example" {
  goal_id = "9a8b7c6d-1234-5678-90ab-cdef12345678"
}

output "goal_name" {
  value = data.clickup_goal.example.goal.name
}

output "goal_percent_completed" {
  value = data.clickup_goal.example.goal.percent_completed
}
