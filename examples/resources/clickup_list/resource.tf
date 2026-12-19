resource "clickup_list" "sprint" {
  folder_id = clickup_folder.engineering.folder_id
  name      = "Sprint 42"
  content   = "Active sprint items and deliverables"
}
