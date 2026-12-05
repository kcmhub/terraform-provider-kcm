# A role on a cluster.
resource "kcm_role_binding" "payments_editor" {
  name         = "payments-team-editor-prod"
  subject_kind = "RoleGroup"
  subject_name = kcm_role_group.payments.name
  role         = "editor"
  scope        = "/groups/prod/clusters/payments"
}

# Operations on the topics whose name starts with a prefix.
resource "kcm_role_binding" "payments_ci_topics" {
  name         = "payments-ci-topics"
  subject_kind = "ServiceAccount"
  subject_name = kcm_service_account.payments_ci.name
  operations   = ["DESCRIBE", "READ", "WRITE"]
  pattern_type = "PREFIXED"
  scope        = "/groups/prod/clusters/payments/topics/payments."
}
