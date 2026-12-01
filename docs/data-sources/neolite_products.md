---
page_title: "biznetgiocloud_neolite_products - Data Source - biznetgiocloud"
description: |-
  List the NEO Lite packages in the account, with specs and price per cycle.
---

# biznetgiocloud_neolite_products (Data Source)

Use this to find a `product_id` instead of hard-coding a number. Package ids are
different for every account.

## Example

```terraform
data "biznetgiocloud_neolite_products" "all" {}

locals {
  # MS 4.2 = 2 vCPU / 4 GB
  product_id = one([
    for p in data.biznetgiocloud_neolite_products.all.products :
    p.product_id if p.cores == 2 && p.memory == 4096
  ])
}
```

## Schema

### Read-Only

- `id` (String) Fixed id of this data source.
- `products` (List of Object) Packages, sorted by `product_id`:
  - `product_id` (Number) Value to use in `biznetgiocloud_neolite_vm`.
  - `name` (String) Package label, for example `MS 4.2`.
  - `description` (String) Free text from the portal.
  - `category_id` (Number), `category_name` (String) Product group.
  - `cores` (Number) vCPU count.
  - `memory` (Number) RAM in MB.
  - `allow_downgrade` (Bool) Whether a downgrade is allowed.
  - `billing` (List of Object) Price per cycle: `label`, `cycle`, `price` (IDR).
