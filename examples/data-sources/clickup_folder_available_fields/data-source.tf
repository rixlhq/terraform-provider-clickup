data "clickup_folder_available_fields" "example" {
  folder_id               = 123456
  include_applied_objects = true
}
