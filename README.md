# Terraform Provider for hiddenprimary.ch

Manage DNS zones on [hiddenprimary.ch](https://hiddenprimary.ch) using Terraform.

## Installation

Build the provider binary from source:

```bash
cd terraform-provider
go build -o terraform-provider-hiddenprimary
```

Place the binary in a [local mirror directory](https://developer.hashicorp.com/terraform/cli/config/config-file#implied-local-mirror-directories) or configure a `dev_overrides` block in your Terraform CLI configuration:

```hcl
# ~/.terraformrc
provider_installation {
  dev_overrides {
    "hiddenprimary.ch/dns/hiddenprimary" = "/path/to/terraform-provider"
  }
  direct {}
}
```

## Provider Configuration

```hcl
provider "hiddenprimary" {
  api_url = "https://api.hiddenprimary.ch/v1"
  api_key = var.hiddenprimary_api_key
}
```

### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `api_url` | string | No | Base URL of the hiddenprimary.ch API. Defaults to `https://api.hiddenprimary.ch/v1`. Can also be set via the `HIDDENPRIMARY_API_URL` environment variable. |
| `api_key` | string | Yes | API key for authentication (sensitive). |

### Environment Variables

Both arguments can be set via environment variables instead of specifying them in HCL:

| Variable | Provider Argument |
|----------|-------------------|
| `HIDDENPRIMARY_API_URL` | `api_url` |
| `HIDDENPRIMARY_API_KEY` | `api_key` |

```bash
export HIDDENPRIMARY_API_URL="https://api.hiddenprimary.ch/v1"
export HIDDENPRIMARY_API_KEY="hp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
```

---

## Resources

### hiddenprimary_zone

Manages a DNS zone.

#### Example

```hcl
resource "hiddenprimary_zone" "example" {
  name        = "example.com"
  primary_ips = ["203.0.113.1", "203.0.113.2"]
}
```

#### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `name` | string | Yes | Domain name of the zone (e.g. `example.com`). Changing this forces recreation of the resource. |
| `primary_ips` | list(string) | Yes | List of primary DNS server IP addresses to pull zone transfers from. |

#### Attributes

The following attributes are exported (read-only):

| Attribute | Type | Description |
|-----------|------|-------------|
| `id` | string | Zone ID. |
| `status` | string | Current zone status (`pending`, `active`, `error`, `deleted`). |
| `serial` | number | SOA serial number of the zone (0 if not yet transferred). |
| `dnssec_mode` | string | DNSSEC signing mode (`none`, `inline`, `sign`, `passthrough`). |
| `transfer_method` | string | Transfer method (`axfr` or `ixfr`). |

#### Import

Existing zones can be imported using the zone ID:

```bash
terraform import hiddenprimary_zone.example 42
```

---

## Data Sources

### hiddenprimary_zone

Look up a zone by name.

#### Example

```hcl
data "hiddenprimary_zone" "main" {
  name = "example.com"
}

output "zone_serial" {
  value = data.hiddenprimary_zone.main.serial
}
```

#### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `name` | string | Yes | Domain name of the zone to look up. |

#### Attributes

| Attribute | Type | Description |
|-----------|------|-------------|
| `id` | string | Zone ID. |
| `status` | string | Current zone status. |
| `serial` | number | SOA serial number. |
| `dnssec_mode` | string | DNSSEC signing mode. |
| `transfer_method` | string | Transfer method. |

---

### hiddenprimary_plans

Retrieve all available billing plans.

#### Example

```hcl
data "hiddenprimary_plans" "all" {}

output "available_plans" {
  value = data.hiddenprimary_plans.all.plans
}
```

#### Attributes

| Attribute | Type | Description |
|-----------|------|-------------|
| `plans` | list(object) | List of billing plans. |

Each plan object contains:

| Field | Type | Description |
|-------|------|-------------|
| `id` | number | Plan ID. |
| `name` | string | Plan name. |
| `max_zones` | number | Maximum number of zones allowed. |
| `price_monthly` | number | Monthly price in cents. |

---

## Full Example

```hcl
terraform {
  required_providers {
    hiddenprimary = {
      source = "hiddenprimary.ch/dns/hiddenprimary"
    }
  }
}

variable "hiddenprimary_api_key" {
  type      = string
  sensitive = true
}

provider "hiddenprimary" {
  api_key = var.hiddenprimary_api_key
}

# Look up available plans
data "hiddenprimary_plans" "all" {}

# Create a zone
resource "hiddenprimary_zone" "primary_domain" {
  name        = "mycompany.com"
  primary_ips = ["198.51.100.10"]
}

resource "hiddenprimary_zone" "secondary_domain" {
  name        = "mycompany.net"
  primary_ips = ["198.51.100.10", "198.51.100.11"]
}

# Look up an existing zone
data "hiddenprimary_zone" "existing" {
  name = "legacy.mycompany.com"
}

output "primary_zone_status" {
  value = hiddenprimary_zone.primary_domain.status
}

output "existing_serial" {
  value = data.hiddenprimary_zone.existing.serial
}
```
