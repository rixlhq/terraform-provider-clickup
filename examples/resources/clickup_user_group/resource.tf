resource "clickup_user_group" "platform" {
  team_id = "123456"
  name    = "Platform Engineering"
  handle  = "platform"

  members = {
    add = [123456]
  }
}
