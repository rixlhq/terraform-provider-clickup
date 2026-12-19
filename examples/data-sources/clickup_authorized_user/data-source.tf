data "clickup_authorized_user" "example" {}

output "current_user" {
  value = {
    id       = data.clickup_authorized_user.example.user.id
    username = data.clickup_authorized_user.example.user.username
    email    = data.clickup_authorized_user.example.user.email
  }
}
