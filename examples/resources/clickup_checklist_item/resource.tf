resource "clickup_checklist_item" "provision" {
  checklist_id = clickup_task_checklist.deploy.checklist_id
  name         = "Run terraform apply"
  resolved     = false
}
