resource "clickup_list_guest" "auditor" {
  list_id          = "901234567"
  guest_id         = "guest_123"
  permission_level = "comment"
}
