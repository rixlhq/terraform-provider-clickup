resource "clickup_key_result" "provider_coverage" {
  goal_id     = clickup_goal.quarterly.goal_id
  name        = "Cover 90% of priority API endpoints"
  owners      = [123456]
  type        = "number"
  unit        = "endpoints"
  steps_start = 0
  steps_end   = 90
}
