---
page_title: "biznetgiocloud_neolite_pro_products - Data Source - biznetgiocloud"
description: |-
  List the NEO Lite Pro packages in the account, with specs and price per cycle.
---

# biznetgiocloud_neolite_pro_products (Data Source)

Same shape as [biznetgiocloud_neolite_products](../data-sources/neolite_products.md),
but for the NEO Lite Pro line (dedicated vCPU, NVMe disk). Package ids are
different from NEO Lite, so a key pair and a package id cannot be mixed between
the two lines.

## Example

```terraform
data "biznetgiocloud_neolite_pro_products" "all" {}

locals {
  pro_84 = one([
    for p in data.biznetgiocloud_neolite_pro_products.all.products :
    p.product_id if p.cores == 4 && p.memory == 8192
  ])
}
```

## Schema

### Read-Only

- `id` (String) Fixed id of this data source.
- `products` (List of Object) Packages, sorted by `product_id`:
  - `product_id` (Number) Value for `biznetgiocloud_neolite_pro_vm`.
  - `name` (String) Package label.
  - `description` (String) Free text from the portal.
  - `category_id` (Number), `category_name` (String) Product group.
  - `cores` (Number) vCPU count.
  - `memory` (Number) RAM in MB.
  - `allow_downgrade` (Bool) Whether a downgrade is allowed.
  - `billing` (List of Object) Price per cycle: `label`, `cycle`, `price` (IDR).
