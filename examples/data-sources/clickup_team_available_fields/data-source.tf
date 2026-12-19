data "clickup_team_available_fields" "example" {
  team_id                 = 123456
  include_applied_objects = true
}
