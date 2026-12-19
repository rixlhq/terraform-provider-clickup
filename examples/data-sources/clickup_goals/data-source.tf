data "clickup_goals" "example" {
  team_id = "123456"
}

output "goal_names" {
  value = [for goal in jsondecode(data.clickup_goals.example.result).goals : goal.name]
}
