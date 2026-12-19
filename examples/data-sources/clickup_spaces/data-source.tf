data "clickup_spaces" "example" {
  team_id  = 123456
  archived = false
}

output "space_ids_by_name" {
  value = {
    for space in data.clickup_spaces.example.spaces :
    space.name => space.id
  }
}
