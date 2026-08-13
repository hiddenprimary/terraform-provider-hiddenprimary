---
page_title: "hiddenprimary_zone Resource - hiddenprimary"
description: |-
  A DNS zone served by hiddenprimary.ch.
---

# hiddenprimary_zone (Resource)

A DNS zone served by hiddenprimary.ch. The zone is fed either by transfer from
your own nameserver, or by uploading its content.

## Example Usage

Transferred from your own nameserver:

```terraform
resource "hiddenprimary_zone" "example" {
  name        = "example.ch"
  primary_ips = ["192.0.2.1", "192.0.2.2"]
}
```

Without a fixed address — for a nameserver on a connection whose address
changes, identified by an authenticated NOTIFY, or for a zone whose content you
upload:

```terraform
resource "hiddenprimary_zone" "homelab" {
  name = "lab.example.ch"
}
```

## Schema

### Required

- `name` (String) The domain name, for example `example.ch`. Changing it
  replaces the zone.

### Optional

- `primary_ips` (List of String) Addresses of your own nameserver, which
  hiddenprimary.ch transfers the zone from. Omit for a zone whose content is
  uploaded, or whose nameserver sits on a changing address.

### Read-Only

- `id` (String) Numeric zone ID.
- `serial` (Number) SOA serial of the copy currently served.
- `status` (String) `pending`, `active` or `error`.
- `transfer_method` (String) The stored transfer method, `axfr` or `ixfr`. Every
  new zone is created as `axfr`, and uploading a zone file does not change it.
  The value does not pick the wire protocol: whether a refresh runs as a full or
  incremental transfer is negotiated per RFC 1995 and cannot be pinned per zone.

## Import

Import an existing zone by its numeric ID, which the portal and the API both
show:

```shell
terraform import hiddenprimary_zone.example 42
```
