resource "clickup_folder_guest" "contractor" {
  folder_id        = clickup_folder.engineering.folder_id
  guest_id         = "guest_123"
  permission_level = "read"
}
