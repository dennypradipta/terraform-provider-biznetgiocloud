---
page_title: "biznetgiocloud_neolite_os_list - Data Source - biznetgiocloud"
description: |-
  OS images available for one NEO Lite package.
---

# biznetgiocloud_neolite_os_list (Data Source)

Each package has its own list of OS images. The value you pass to `select_os` is
`oss[].name`.

## Example

```terraform
data "biznetgiocloud_neolite_os_list" "ubuntu" {
  product_id = 740
}

locals {
  select_os = one([
    for image in data.biznetgiocloud_neolite_os_list.ubuntu.oss :
    image.name if can(regex("^ubuntu", image.name))
  ])
}
```

## Schema

### Required

- `product_id` (Number) The package to ask about.

### Read-Only

- `id` (String) Fixed id of this data source.
- `oss` (List of Object) Available images:
  - `name` (String) Value for `select_os`.
  - `vmid` (Number) Proxmox template id.
  - `node` (String) Node that stores the template.
  - `maxmem` (Number) Memory limit of the template, in MB.
  - `maxcpu` (Number) CPU limit of the template.
