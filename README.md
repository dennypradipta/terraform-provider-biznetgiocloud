# Terraform provider for Biznet GIO Cloud (unofficial)

Manage Biznet GIO services with Terraform. This provider talks to the
[Biznet GIO Portal API](https://api.portal.biznetgio.com/v1/docs).

**Important:** every create and every upgrade makes a **real paid order** on your
account. The API has no dry-run mode. Read [Costs](#costs) before you run `apply`.

**Unofficial.** This provider is not built, maintained, or endorsed by
PT Biznet Gio Nusantara. Use it at your own risk.

## What works today

| Kind | Name | What it does |
| --- | --- | --- |
| Data source | `biznetgiocloud_neolite_products` | List NEO Lite packages with CPU, RAM, and price |
| Data source | `biznetgiocloud_neolite_pro_products` | Same, for NEO Lite Pro |
| Data source | `biznetgiocloud_neolite_os_list` | OS images for one NEO Lite package |
| Data source | `biznetgiocloud_neolite_pro_os_list` | OS images for one NEO Lite Pro package |
| Resource | `biznetgiocloud_neolite_keypair` | Create an SSH key pair (NEO Lite pool) |
| Resource | `biznetgiocloud_neolite_pro_keypair` | Create an SSH key pair (NEO Lite Pro pool) |
| Resource | `biznetgiocloud_neolite_vm` | Order and manage a NEO Lite VM |
| Resource | `biznetgiocloud_neolite_pro_vm` | Order and manage a NEO Lite Pro VM |

NEO Lite Pro uses the same arguments as NEO Lite, so the two resources behave the
same. The difference is the product: Pro has dedicated vCPU and its own package
ids. Support for NEO Metal, NEO GPU, and Object Storage comes later.

-> Key pairs are not shared between product lines. A NEO Lite `keypair_id` will
not work on a NEO Lite Pro VM, and the other way around.

## Requirements

- Terraform 1.5 or newer
- A Biznet GIO account with a payment method saved
- An API token: log in to the [portal](https://portal.biznetgio.com), open
  **Generate API Key**, and copy it. The token is shown only once.

## Quick start

```bash
export BIZNETGIOCLOUD_API_KEY="your-token"
```

Save this as `main.tf` in a **new, empty directory**. Terraform reads every
`.tf` file in the current directory as one configuration, so the file name is
arbitrary — what matters is that all blocks live in the same directory.

```terraform
terraform {
  required_providers {
    biznetgiocloud = {
      source  = "dennypradipta/biznetgiocloud"
      version = ">= 0.1.0"
    }
  }
}

provider "biznetgiocloud" {}

data "biznetgiocloud_neolite_products" "all" {}

# Find the package with 2 vCPU and 4 GB RAM.
locals {
  ms_42 = one([
    for p in data.biznetgiocloud_neolite_products.all.products :
    p.product_id if p.cores == 2 && p.memory == 4096
  ])
}

resource "biznetgiocloud_neolite_keypair" "main" {
  name = "example"
}

resource "biznetgiocloud_neolite_vm" "web" {
  vm_name              = "example-web"    # 6 to 16 characters
  ssh_and_console_user = "exampleuser"    # 6 to 32 characters
  console_password     = "ChangeMe123"    # letters + digits, min. 8
  product_id           = local.ms_42
  select_os            = "ubuntu-22.04"
  keypair_id           = biznetgiocloud_neolite_keypair.main.keypair_id
  cycle                = "m"              # m = monthly
}

output "ip_address" {
  value = biznetgiocloud_neolite_vm.web.ip_address
}
```

What each block does:

- `terraform { required_providers { ... } }` — declares the provider plugin and
  the version to use. `terraform init` downloads it, and must be re-run after
  this block changes. Keeping it in its own `versions.tf` is common.
- `provider "biznetgiocloud" {}` — configures the provider. It is empty here
  because the token comes from `BIZNETGIOCLOUD_API_KEY`; values set in this
  block override environment variables.
- `data` — read-only lookup at plan time, here the product catalog.
- `locals` — values computed inside the configuration, here picking a
  `product_id` from the catalog by vCPU/RAM.
- `resource` — what Terraform creates: the SSH keypair and the VM.
- `output` — values printed after apply, here the VM's public IP.

You can split the blocks across files (`versions.tf`, `main.tf`, `outputs.tf`,
…) without changing behaviour, as long as they stay in the same directory.

Then, from that same directory:

```bash
terraform init
terraform plan
terraform apply
```

## Provider arguments

You can leave the provider block empty and use environment variables instead.
Values written in the block win over the environment.

| Argument | Environment | Default |
| --- | --- | --- |
| `api_key` | `BIZNETGIOCLOUD_API_KEY`, then `BIZNETGIO_API_KEY` | none (required) |
| `base_url` | `BIZNETGIOCLOUD_BASE_URL`, then `BIZNETGIO_BASE_URL` | `https://api.portal.biznetgio.com/v1` |
| `timeout` (seconds, per HTTP request) | — | `30` |

## VM resource in short

Read and write:

- `product_id` — the package. Changing it runs *change package*, which creates a
  new invoice.
- `keypair_id` — changing it runs *change keypair*.
- `vm_name` — changing it renames the service.
- `disk_size` — size in GB. You can only make it bigger.
- `power_state` — `start`, `stop`, `suspend`, `resume`, `shutdown`, `reset`.
  The provider calls the API only when the value changes.
- `rebuild_os` — reinstall the OS. **This deletes the disk content.** It runs
  only when the value changes. To run it again with the same image, add a
  suffix, for example `"ubuntu-22.04#${timestamp()}"`. The provider sends only
  the part before `#`.
- `pay_with_credit_card` — `true` (default) charges the saved card right away.
  `false` leaves the invoice unpaid, and the VM stays `Pending` until you pay
  in the portal.

Fixed after creation. The provider raises an error if you change them:
`cycle`, `select_os`, `ssh_and_console_user`, `console_password`, `promocode`,
`description`.

Read-only, useful ones: `id` (account id), `status`, `ip_address`, `domain`,
`product_name`, `next_due`, `recurring_amount`, `osname`, `region`,
`cipassword` (sensitive), `raw` (sensitive, secret fields masked).

## Costs

Biznet GIO price list for NEO Lite (public list prices, check your own catalog):

| Package | vCPU | RAM | Price / month |
| --- | --- | --- | --- |
| XS 1.1 | 1 | 1 GB | Rp59.000 |
| SS 2.1 | 1 | 2 GB | Rp80.000 |
| MS 4.2 | 2 | 4 GB | Rp139.000 |
| MM 8.4 | 4 | 8 GB | Rp269.000 |
| LL 16.8 | 8 | 16 GB | Rp459.000 |

The table only covers NEO Lite. NEO Lite Pro is a different price list: read it
from `data.biznetgiocloud_neolite_pro_products` (field `billing[].price`), which
returns the price for your account. Extra disk costs Rp1.650/GB/month.

`terraform destroy` cancels the service and deletes the disk. Data is gone.

## Import

```bash
terraform import biznetgiocloud_neolite_vm.web 9001
terraform import biznetgiocloud_neolite_keypair.main 325674
```

The portal cannot return `console_password`, and it returns a key pair secret
only once at creation. After an import these fields stay empty. Terraform fills
them from your configuration on the next apply.

## Why this provider exists

The older community provider (`shirasakaren/biznetgio`, v0.1.0) cannot plan a VM:

- The portal sends `product_id` as a string (`"740"`), but the provider reads it
  as a 64-bit integer, so the catalog call fails.
- The `last_invoice` field uses a plain Go struct. Terraform needs an object
  type there, so planning a new VM fails with `Value Conversion Error`.

This provider handles both:

- Every numeric field accepts a number or a quoted number.
- The response envelope `{success, code, message, data}` is checked. If
  `success` is `false`, the call fails even when HTTP says `200`.
- Secret keys in the raw response are masked before they are stored in state.
- Transient errors (429, 5xx) are retried three times with a short backoff.

## Development

You need Go 1.25 or newer. With Nix you need nothing else:

```bash
nix shell nixpkgs#go --command make test
nix shell nixpkgs#go --command make build
```

Layout:

```
internal/api/      HTTP client, response types, polling
internal/provider/ provider, resources, data sources
docs/              registry documentation (written by hand)
examples/          .tf files used in the docs
```

There is no acceptance test suite on purpose. Tests would create paid orders.
The unit tests cover the client, the envelope, retries, and polling against a
fake HTTP server.

## Continuous integration

The workflow file lives in `contrib/workflows/build.yml`. GitHub refuses to push
files under `.github/workflows/` unless the token has the `workflow` scope, so it
is not active yet. To turn it on:

```bash
gh auth refresh -s workflow
mkdir -p .github/workflows
cp contrib/workflows/build.yml .github/workflows/build.yml
git add .github/workflows
git commit -m "ci: run build, test, and goreleaser"
git push
```

The workflow runs `go vet`, `go test`, and a `gofmt` check on every push and pull
request. It runs GoReleaser when a `v*` tag is pushed.

## Release

1. Push `main` to GitHub.
2. Tag a version and push the tag:
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```
3. The CI workflow runs GoReleaser. It builds binaries for Linux, macOS,
   Windows, and FreeBSD, then creates a GitHub release with `.zip` files and a
   checksum file.
4. The Terraform Registry reads the release automatically. The namespace is your
   GitHub user and the name is the part after `terraform-provider-`. It can take
   up to one hour.

If you sign the checksum file with GPG, uncomment the `signs` block in
`.goreleaser.yml`. An unsigned release is also accepted by the registry.

## License

Mozilla Public License 2.0. See [LICENSE](LICENSE).
