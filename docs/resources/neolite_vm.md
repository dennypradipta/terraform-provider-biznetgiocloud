---
page_title: "biznetgiocloud_neolite_vm - Resource - biznetgiocloud"
description: |-
  A NEO Lite VPS (KVM) in Biznet GIO.
---

# biznetgiocloud_neolite_vm (Resource)

Orders a NEO Lite VM, waits until it is `Active`, then manages name, key pair,
package, disk size, power state, and OS rebuild.

-> Create, package change, and disk resize each create a new invoice.

## Example

```terraform
resource "biznetgiocloud_neolite_keypair" "main" {
  name = "rlwn"
}

resource "biznetgiocloud_neolite_vm" "proxy" {
  vm_name              = "rlwn-proxy"
  ssh_and_console_user = "rlwnadmin"
  console_password     = "ChangeMe123"
  product_id           = 740
  select_os            = "ubuntu-22.04"
  keypair_id           = biznetgiocloud_neolite_keypair.main.keypair_id
  cycle                = "m"

  timeouts = {
    create = "30m"
    update = "30m"
    delete = "15m"
  }
}
```

## Schema

### Required

- `product_id` (Number) NEO Lite package. A new value runs *change package*.
- `select_os` (String) OS image name from `biznetgiocloud_neolite_os_list`. Fixed
  after creation; use `rebuild_os` to change the OS later.
- `keypair_id` (Number) SSH key pair. A new value runs *change keypair*.
- `cycle` (String) Billing cycle: `m`, `a`, `q`, `s`, `b`, `t`, `p4`, `p5`.
  Fixed after creation.
- `ssh_and_console_user` (String) Cloud-init user, 6-32 characters, letters,
  digits, dot, dash. Fixed after creation.
- `console_password` (String, Sensitive) Minimum 8 characters, letters and digits
  only, with at least one uppercase letter, one lowercase letter, and one digit.
  Fixed after creation.

### Optional

- `vm_name` (String) Service name, 6-16 characters. Can be changed.
- `description` (String) Free text. Fixed after creation.
- `pay_with_credit_card` (Boolean) Default `true`. Also used for package change
  and disk resize.
- `promocode` (String) Portal promo code. Fixed after creation.
- `power_state` (String) One of `start`, `stop`, `suspend`, `resume`, `shutdown`,
  `reset`. The API is called only when the value changes.
- `rebuild_os` (String) Reinstall the OS. **Disk content is deleted.** Runs only
  when the value changes. To run it again with the same image, append a marker,
  for example `"ubuntu-22.04#${timestamp()}"`; only the part before `#` is sent.
- `disk_size` (Number) Target size in GB. Only larger values are accepted.
- `timeouts` (Block) `create` (default 20m), `update` (20m), `delete` (10m).

### Read-Only

- `id` (String) Account id in the portal.
- `status` (String) `Active`, `Pending`, `Suspended`, or `Terminated`.
- `ip_address` (String) The `domain` field parsed as an IP address. Empty if the
  portal stores a hostname there.
- `domain`, `order_id`, `next_due`, `billingcycle`, `product_name`, `osname`,
  `region`, `region_label`, `ciuser`, `uptime`, `maxdisk`, `maxmem`, `mem`,
  `cpus`, `recurring_amount`, `last_invoice_id`, `last_invoice_status`
- `cipassword` (String, Sensitive) Cloud-init password.
- `raw` (String, Sensitive) Last account response from the API, with secret
  fields replaced by `***`.

## Import

```shell
terraform import biznetgiocloud_neolite_vm.proxy 9001
```

The API cannot return `console_password`. After an import it stays empty in state
and Terraform takes it from your configuration on the next apply.
