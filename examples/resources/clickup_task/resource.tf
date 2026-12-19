resource "clickup_task" "infra_task" {
  list_id     = clickup_list.sprint.id
  name        = "Automate Infrastructure"
  description = "Provision cloud infrastructure and CI/CD pipelines"
  priority    = 1
  status      = "to do"

  assignees = {
    add = [123456]
  }

  custom_fields = [
    {
      id    = "field_123"
      value = jsonencode("Platform")
    },
  ]
}
