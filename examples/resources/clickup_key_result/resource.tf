resource "clickup_key_result" "provider_coverage" {
  goal_id     = "9a8b7c6d-1234-5678-90ab-cdef12345678"
  name        = "Cover 90% of priority API endpoints"
  owners      = [123456]
  type        = "number"
  unit        = "endpoints"
  steps_start = 0
  steps_end   = 90
}
