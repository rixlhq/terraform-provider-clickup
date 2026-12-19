resource "clickup_list_comment" "kickoff" {
  list_id      = "901234567"
  comment_text = "Sprint 42 planning kicks off Monday."
  notify_all   = true
}
