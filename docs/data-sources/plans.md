---
page_title: "hiddenprimary_plans Data Source - hiddenprimary"
description: |-
  The plans available on hiddenprimary.ch.
---

# hiddenprimary_plans (Data Source)

The plans available on hiddenprimary.ch. Useful for checking a zone count
against the limit of the plan you are on.

Requires an API key with the `account:read` scope.

## Example Usage

```terraform
data "hiddenprimary_plans" "all" {}

output "plan_names" {
  value = [for p in data.hiddenprimary_plans.all.plans : p.name]
}
```

## Schema

### Read-Only

- `plans` (List of Object) The available plans, each with:
  - `id` (Number) Plan ID.
  - `name` (String) Plan name.
  - `max_zones` (Number) Zones included before extra-zone pricing applies.
  - `price_monthly` (Number) Monthly price **in cents**, CHF.
