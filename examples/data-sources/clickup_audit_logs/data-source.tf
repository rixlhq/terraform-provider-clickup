data "clickup_audit_logs" "example" {
  workspace_id  = "123456"
  applicability = "user-activity"
}
