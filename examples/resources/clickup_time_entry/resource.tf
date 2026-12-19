resource "clickup_time_entry" "infra_work" {
  team_id     = "123456"
  start       = 1735689600000
  duration    = 3600000
  description = "Provisioned ClickUp resources with Terraform"
  billable    = true
  assignee    = 123456
}
