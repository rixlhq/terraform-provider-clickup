data "clickup_filtered_team_tasks" "example" {
  team_id        = 123456
  include_closed = true
  page           = 0
}
