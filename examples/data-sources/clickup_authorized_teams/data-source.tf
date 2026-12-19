data "clickup_authorized_teams" "example" {}

output "team_ids" {
  value = [for team in data.clickup_authorized_teams.example.teams : team.id]
}
