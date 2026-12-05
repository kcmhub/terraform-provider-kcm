resource "kcm_kafka_cluster" "payments" {
  name         = "prod-payments"
  display_name = "payments"

  # The environment, by uid (or by name with `group = "prod"`).
  environment_uid = kcm_group.prod.uid

  bootstrap_servers = "broker-1:9093,broker-2:9093"
  security_protocol = "SASL_SSL"
  sasl_mechanism    = "SCRAM-SHA-512"
  sasl_username     = "kcm"

  # Names of files in the secrets directory of KCM (KCM_IAC_SECRETS_DIR), never the values.
  sasl_password_file           = "payments-sasl-password"
  ssl_truststore_file          = "payments-truststore.jks"
  ssl_truststore_password_file = "payments-truststore-password"
}
