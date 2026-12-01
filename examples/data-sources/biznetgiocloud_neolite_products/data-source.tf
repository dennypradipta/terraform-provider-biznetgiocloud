data "biznetgiocloud_neolite_products" "all" {}

# Pick the 2 vCPU / 4 GB package without hard-coding the id.
locals {
  ms_42 = one([
    for p in data.biznetgiocloud_neolite_products.all.products :
    p.product_id if p.cores == 2 && p.memory == 4096
  ])
}

output "ms_42_product_id" {
  value = local.ms_42
}
