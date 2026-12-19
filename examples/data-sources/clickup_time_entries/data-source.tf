data "clickup_time_entries" "example" {
  team_id    = "123456"
  start_date = "1735689600000"
  end_date   = "1767225600000"
}

output "time_entry_ids" {
  value = [for entry in jsondecode(data.clickup_time_entries.example.result).data : entry.id]
}
