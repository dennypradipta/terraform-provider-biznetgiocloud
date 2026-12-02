---
page_title: "Biznet GIO Cloud Provider"
description: |-
  Unofficial Terraform provider for Biznet GIO (NEO Lite for now) through the Portal API.
---

# Biznet GIO Cloud Provider

Manage Biznet GIO services through the Portal API
(`https://api.portal.biznetgio.com/v1`). One token works for every product.

-> **Unofficial provider.** It is not built, maintained, or endorsed by
PT Biznet Gio Nusantara. Every create and upgrade is a real paid order. The API
has no dry-run mode.

## Example

```terraform
terraform {
  required_providers {
    biznetgiocloud = {
      source  = "dennypradipta/biznetgiocloud"
      version = ">= 0.1.0"
    }
  }
}

provider "biznetgiocloud" {
  # api_key can come from BIZNETGIOCLOUD_API_KEY
}
```

## Argument Reference

Values set here win over environment variables.

- `api_key` (Sensitive, Optional) Token from the portal menu **Generate API Key**.
  Environment: `BIZNETGIOCLOUD_API_KEY`, then `BIZNETGIO_API_KEY`.
- `base_url` (Optional) Default `https://api.portal.biznetgio.com/v1`.
  Environment: `BIZNETGIOCLOUD_BASE_URL`, then `BIZNETGIO_BASE_URL`.
- `timeout` (Optional) HTTP timeout per request, in seconds. Default `30`.

## What is supported

- Data sources: `biznetgiocloud_neolite_products`, `biznetgiocloud_neolite_os_list`
- Resources: `biznetgiocloud_neolite_keypair`, `biznetgiocloud_neolite_vm`

NEO Lite Pro, NEO Metal, NEO GPU, and Object Storage are not implemented yet.
