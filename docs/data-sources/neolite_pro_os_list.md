---
page_title: "biznetgiocloud_neolite_pro_os_list - Data Source - biznetgiocloud"
description: |-
  OS images available for one NEO Lite Pro package.
---

# biznetgiocloud_neolite_pro_os_list (Data Source)

Each package has its own list of OS images. The value you pass to `select_os` is
`oss[].name`.

## Example

```terraform
data "biznetgiocloud_neolite_pro_products" "all" {}

data "biznetgiocloud_neolite_pro_os_list" "ubuntu" {
  product_id = one([
    for p in data.biznetgiocloud_neolite_pro_products.all.products :
    p.product_id if p.cores == 4 && p.memory == 8192
  ])
}

locals {
  select_os = one([
    for image in data.biznetgiocloud_neolite_pro_os_list.ubuntu.oss :
    image.name if can(regex("^ubuntu", image.name))
  ])
}
```

## Schema

### Required

- `product_id` (Number) The NEO Lite Pro package to ask about.

### Read-Only

- `id` (String) Fixed id of this data source.
- `oss` (List of Object) Available images:
  - `name` (String) Value for `select_os`.
  - `vmid` (Number) Proxmox template id.
  - `node` (String) Node that stores the template.
  - `maxmem` (Number) Memory limit of the template, in MB.
  - `maxcpu` (Number) CPU limit of the template.
