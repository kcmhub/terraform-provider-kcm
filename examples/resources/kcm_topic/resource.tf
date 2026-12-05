resource "kcm_topic" "orders" {
  name               = "prod-payments-orders"
  cluster_uid        = kcm_kafka_cluster.payments.uid
  topic_name         = "payments.orders"
  partitions         = 6
  replication_factor = 3

  configs = {
    "retention.ms"   = "604800000"
    "cleanup.policy" = "delete"
  }
}
