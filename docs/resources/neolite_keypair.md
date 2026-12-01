---
page_title: "biznetgiocloud_neolite_keypair - Resource - biznetgiocloud"
description: |-
  An SSH key pair in the NEO Lite pool.
---

# biznetgiocloud_neolite_keypair (Resource)

The portal generates the key pair. The private key appears only once, in the
create response, and is kept in state.

-> A NEO Lite key pair cannot be used by NEO Lite Pro, NEO Metal, or NEO GPU.

## Example

```terraform
resource "biznetgiocloud_neolite_keypair" "main" {
  name = "rlwn"
}

output "private_key" {
  value     = biznetgiocloud_neolite_keypair.main.private_key
  sensitive = true
}
```

Save it to a file once:

```bash
terraform output -raw private_key > rlwn.key
chmod 600 rlwn.key
```

## Schema

### Required

- `name` (String) Key pair name. Changing the name creates a new key pair.

### Read-Only

- `id` (String) Same value as `keypair_id`.
- `keypair_id` (Number) Value for `biznetgiocloud_neolite_vm`.
- `public_key` (String) Public key from the portal.
- `private_key` (String, Sensitive) Only present in the create response.

## Import

```shell
terraform import biznetgiocloud_neolite_keypair.main 1234
```

The private key cannot be read back, so it stays empty for an imported key pair.
