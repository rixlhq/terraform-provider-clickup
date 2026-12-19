resource "clickup_space_tag" "urgent" {
  space_id = clickup_space.engineering.id

  tag = {
    name   = "urgent"
    tag_fg = "#FFFFFF"
    tag_bg = "#FF0000"
  }
}
