resource "kcm_role_group" "payments" {
  name        = "payments-team"
  description = "Payments squad"
  members     = ["alice@corp.com", "bob@corp.com"]
}
