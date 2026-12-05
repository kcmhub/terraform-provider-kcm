resource "kcm_ksql_endpoint" "payments" {
  name         = "prod-payments-ksql"
  display_name = "payments"
  cluster_uid  = kcm_kafka_cluster.payments.uid

  base_url            = "https://ksqldb.example.com:8088"
  auth_type           = "BASIC"
  basic_username      = "kcm"
  basic_password_file = "payments-ksql-password"
  allow_writes        = false
}
