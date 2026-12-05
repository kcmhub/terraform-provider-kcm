resource "kcm_service_account" "payments_ci" {
  name        = "payments-ci"
  description = "Deployment pipeline of the payments services"
}
