# Any object of KCM as code, managed or not, as JSON.
data "kcm_object" "orders" {
  kind = "Topic"
  name = "prod-payments-orders"
}

output "orders_managed_by" {
  value = data.kcm_object.orders.managed_by
}

output "orders_partitions" {
  value = jsondecode(data.kcm_object.orders.spec_json).partitions
}
