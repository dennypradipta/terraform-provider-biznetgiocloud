---
page_title: "biznetgiocloud_neolite_pro_vm - Resource - biznetgiocloud"
description: |-
  A NEO Lite Pro VPS (dedicated vCPU) in Biznet GIO.
---

# biznetgiocloud_neolite_pro_vm (Resource)

Works exactly like [biznetgiocloud_neolite_vm](neolite_vm.md), but for the NEO
Lite Pro line. Orders the VM, waits until it is `Active`, then manages name, key
pair, package, disk size, power state, and OS rebuild.

-> Create, package change, and disk resize each create a new invoice.

-> NEO Lite Pro has its own key pair pool. Use
[biznetgiocloud_neolite_pro_keypair](neolite_pro_keypair.md) here, not the NEO
Lite one.

## Example

```terraform
data "biznetgiocloud_neolite_pro_products" "all" {}

locals {
  pro_84 = one([
    for p in data.biznetgiocloud_neolite_pro_products.all.products :
    p.product_id if p.cores == 4 && p.memory == 8192
  ])
}

data "biznetgiocloud_neolite_pro_os_list" "ubuntu" {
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
  select_os            = data.biznetgiocloud_neolite_pro_os_list.ubuntu.oss[0].name
  keypair_id           = biznetgiocloud_neolite_pro_keypair.main.keypair_id
  cycle                = "m"
  disk_size            = 100

  timeouts = {
    create = "30m"
    update = "30m"
    delete = "15m"
  }
}
```

## Schema

Same arguments as `biznetgiocloud_neolite_vm`.

### Required

- `product_id` (Number) NEO Lite Pro package. A new value runs *change package*.
- `select_os` (String) OS image from `biznetgiocloud_neolite_pro_os_list`. Fixed
  after creation.
- `keypair_id` (Number) Key pair from the NEO Lite Pro pool.
- `cycle` (String) `m`, `a`, `q`, `s`, `b`, `t`, `p4`, `p5`. Fixed after creation.
- `ssh_and_console_user` (String) 6-32 characters. Fixed after creation.
- `console_password` (String, Sensitive) Minimum 8 characters, letters and digits,
  with uppercase, lowercase, and a digit. Fixed after creation.

### Optional

- `vm_name`, `description`, `pay_with_credit_card`, `promocode`, `power_state`,
  `rebuild_os`, `disk_size`, `timeouts` — see
  [biznetgiocloud_neolite_vm](neolite_vm.md).
- `disk_size` is applied after the VM is active, because the order itself always
  uses the package default.

### Read-Only

- `id`, `status`, `ip_address`, `domain`, `order_id`, `next_due`, `billingcycle`,
  `product_name`, `osname`, `region`, `region_label`, `ciuser`, `cipassword`,
  `uptime`, `maxdisk`, `maxmem`, `mem`, `cpus`, `recurring_amount`,
  `last_invoice_id`, `last_invoice_status`, `raw`.

## Import

```shell
terraform import biznetgiocloud_neolite_pro_vm.app 9001
```
