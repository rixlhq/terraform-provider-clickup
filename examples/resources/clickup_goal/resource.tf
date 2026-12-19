resource "clickup_goal" "quarterly" {
  team_id         = "123456"
  name            = "Ship ClickUp Terraform provider v1"
  description     = "Deliver the Q1 platform automation milestones"
  color           = "#4A90E2"
  due_date        = 1767225600000
  multiple_owners = false
  owners          = [123456]
}
