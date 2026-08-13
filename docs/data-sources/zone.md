---
page_title: "hiddenprimary_zone Data Source - hiddenprimary"
description: |-
  Look up a zone that already exists on hiddenprimary.ch.
---

# hiddenprimary_zone (Data Source)

Look up a zone that already exists on hiddenprimary.ch — one created in the
portal, or by a different Terraform configuration.

## Example Usage

```terraform
data "hiddenprimary_zone" "existing" {
  name = "example.ch"
}

output "zone_status" {
  value = data.hiddenprimary_zone.existing.status
}
```

## Schema

### Required

- `name` (String) The domain name to look up.

### Read-Only

- `id` (String) Numeric zone ID.
- `serial` (Number) SOA serial of the copy currently served.
- `status` (String) `pending`, `active` or `error`.
- `transfer_method` (String) The stored transfer method, `axfr` or `ixfr`. Every
  new zone is created as `axfr`, and uploading a zone file does not change it.
