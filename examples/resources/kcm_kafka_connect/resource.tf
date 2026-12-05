resource "kcm_kafka_connect" "payments" {
  name         = "prod-payments-connect"
  display_name = "payments"
  cluster_uid  = kcm_kafka_cluster.payments.uid

  url                      = "https://connect.example.com:8083"
  basic_auth_username      = "kcm"
  basic_auth_password_file = "payments-connect-password"
}
