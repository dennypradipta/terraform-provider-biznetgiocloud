---
page_title: "biznetgiocloud_neolite_pro_keypair - Resource - biznetgiocloud"
description: |-
  An SSH key pair in the NEO Lite Pro pool.
---

# biznetgiocloud_neolite_pro_keypair (Resource)

The same behaviour as [biznetgiocloud_neolite_keypair](neolite_keypair.md), but
the key lands in the NEO Lite Pro pool. Key pairs are **not shared** between
NEO Lite, NEO Lite Pro, NEO Metal, and NEO GPU.

## Example

```terraform
resource "biznetgiocloud_neolite_pro_keypair" "main" {
  name = "rlwn-pro"
}

output "private_key" {
  value     = biznetgiocloud_neolite_pro_keypair.main.private_key
  sensitive = true
}
```

## Schema

### Required

- `name` (String) Key pair name. Changing the name creates a new key pair.

### Read-Only

- `id` (String) Same value as `keypair_id`.
- `keypair_id` (Number) Value for `biznetgiocloud_neolite_pro_vm`.
- `public_key` (String) Public key from the portal.
- `private_key` (String, Sensitive) Only present in the create response.

## Import

```shell
terraform import biznetgiocloud_neolite_pro_keypair.main 424200
```
