data "kcm_environment" "prod" {
  name = "prod" # or uid = "prod-1a2b3c"
}

# Reference the environment by its uid, which does not change when it is renamed.
resource "kcm_kafka_cluster" "billing" {
  name              = "prod-billing"
  environment_uid   = data.kcm_environment.prod.uid
  bootstrap_servers = "billing-1:9093"
  security_protocol = "SSL"
}
