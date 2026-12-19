resource "clickup_folderless_list" "backlog" {
  space_id = clickup_space.engineering.id
  name     = "Backlog"
  content  = "Unprioritised work items"
}
