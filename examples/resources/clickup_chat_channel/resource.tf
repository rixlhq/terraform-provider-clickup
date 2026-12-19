resource "clickup_chat_channel" "devops" {
  workspace_id = "123456"
  name         = "devops-alerts"
  description  = "Deployment and incident notifications"
  topic        = "Infrastructure"
  visibility   = "PUBLIC"
}
