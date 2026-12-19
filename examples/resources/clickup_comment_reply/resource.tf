resource "clickup_comment_reply" "ack" {
  parent_comment_id = "comment_123"
  comment_text      = "Acknowledged - working on this now."
  resolved          = false
}
