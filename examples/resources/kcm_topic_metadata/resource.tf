resource "kcm_topic_metadata" "orders" {
  name        = "prod-payments-orders"
  cluster_uid = kcm_kafka_cluster.payments.uid
  topic       = kcm_topic.orders.topic_name

  spec_json = jsonencode({
    description    = "Orders placed by the customers"
    tags           = ["orders", "pii"]
    classification = { dataSensitivity = "CONFIDENTIAL", containsPii = true }
    ownership      = { ownerTeam = "payments", ownerContact = "payments@corp.com" }
  })
}
