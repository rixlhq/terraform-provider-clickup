resource "clickup_folder" "engineering" {
  space_id = clickup_space.engineering.id
  name     = "Engineering"
}
