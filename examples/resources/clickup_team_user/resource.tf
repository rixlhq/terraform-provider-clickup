resource "clickup_team_user" "platform_engineer" {
  team_id  = "123456"
  email    = "engineer@example.com"
  admin    = false
  username = "Platform Engineer"
}
