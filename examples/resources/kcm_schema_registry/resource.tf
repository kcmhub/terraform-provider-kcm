resource "kcm_schema_registry" "payments" {
  name         = "prod-payments-registry"
  display_name = "payments"
  cluster_uid  = kcm_kafka_cluster.payments.uid

  url                = "https://schema-registry.example.com:8081"
  auth_username      = "kcm"
  auth_password_file = "payments-registry-password"
  default_registry   = true
}
