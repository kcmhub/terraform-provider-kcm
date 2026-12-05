data "kcm_environment" "prod" {
  name = "prod"
}

data "kcm_kafka_cluster" "payments" {
  name            = "payments"
  environment_uid = data.kcm_environment.prod.uid
}

# Or by name within the environment name, or by uid alone:
#   name = "payments", environment_name = "prod"
#   uid  = "payments-1a2b3c"

resource "kcm_topic" "refunds" {
  name               = "prod-payments-refunds"
  cluster_uid        = data.kcm_kafka_cluster.payments.uid
  topic_name         = "payments.refunds"
  partitions         = 3
  replication_factor = 3
}
