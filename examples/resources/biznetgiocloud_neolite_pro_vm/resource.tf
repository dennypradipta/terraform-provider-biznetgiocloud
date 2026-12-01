data "biznetgiocloud_neolite_pro_products" "all" {}

# Find the 4 vCPU / 8 GB dedicated package.
locals {
  pro_84 = one([
    for p in data.biznetgiocloud_neolite_pro_products.all.products :
    p.product_id if p.cores == 4 && p.memory == 8192
  ])
}

data "biznetgiocloud_neolite_pro_os_list" "app" {
  product_id = local.pro_84
}

resource "biznetgiocloud_neolite_pro_keypair" "main" {
  name = "rlwn-pro"
}

resource "biznetgiocloud_neolite_pro_vm" "app" {
  vm_name              = "rlwn-pro-app"
  ssh_and_console_user = "rlwnadmin"
  console_password     = "ChangeMe123"
  product_id           = local.pro_84
  select_os            = data.biznetgiocloud_neolite_pro_os_list.app.oss[0].name
  keypair_id           = biznetgiocloud_neolite_pro_keypair.main.keypair_id
  cycle                = "m"
  disk_size            = 100
}

output "ip_address" {
  value = biznetgiocloud_neolite_pro_vm.app.ip_address
}
