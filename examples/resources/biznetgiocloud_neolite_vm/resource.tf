data "biznetgiocloud_neolite_products" "all" {}

data "biznetgiocloud_neolite_os_list" "ubuntu" {
  product_id = one([
    for p in data.biznetgiocloud_neolite_products.all.products :
    p.product_id if p.cores == 2 && p.memory == 4096
  ])
}

resource "biznetgiocloud_neolite_keypair" "main" {
  name = "rlwn"
}

resource "biznetgiocloud_neolite_vm" "proxy" {
  vm_name              = "rlwn-proxy"
  description          = "Reverse proxy"
  ssh_and_console_user = "rlwnadmin"
  console_password     = "ChangeMe123"
  product_id           = data.biznetgiocloud_neolite_os_list.ubuntu.product_id
  select_os            = data.biznetgiocloud_neolite_os_list.ubuntu.oss[0].name
  keypair_id           = biznetgiocloud_neolite_keypair.main.keypair_id
  cycle                = "m"

  timeouts = {
    create = "30m"
    update = "30m"
    delete = "15m"
  }
}

# The portal stores the public IP in the domain field.
output "ip_address" {
  value = biznetgiocloud_neolite_vm.proxy.ip_address
}
