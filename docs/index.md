---
page_title: "hiddenprimary Provider"
description: |-
  Manage DNS zones on hiddenprimary.ch, a managed secondary DNS service for a hidden primary.
---

# hiddenprimary Provider

Manage DNS zones on [hiddenprimary.ch](https://hiddenprimary.ch). Your own
nameserver stays private; hiddenprimary.ch takes a copy of each zone and answers
the public internet for it.

## Example Usage

```terraform
terraform {
  required_providers {
    hiddenprimary = {
      source  = "hiddenprimary/hiddenprimary"
      version = "~> 1.0"
    }
  }
}

provider "hiddenprimary" {
  # api_key can also come from HIDDENPRIMARY_API_KEY
  api_key = var.hiddenprimary_api_key
}

resource "hiddenprimary_zone" "example" {
  name        = "example.ch"
  primary_ips = ["192.0.2.1"]
}
```

## Authentication

Create an API key in the portal under **Account → API keys**. The provider needs
the `zones:read` and `zones:write` scopes; `hiddenprimary_plans` additionally
needs `account:read`.

Supply it either as an argument or through the environment:

```shell
export HIDDENPRIMARY_API_KEY="hp_sk_..."
```

Prefer the environment variable or a variable marked `sensitive` — an API key
written into a `.tf` file ends up in version control.

## Schema

### Optional

- `api_key` (String, Sensitive) API key for the hiddenprimary.ch API. May also be
  set with the `HIDDENPRIMARY_API_KEY` environment variable. One of the two is
  required: without a key the provider fails to configure.
- `api_url` (String) Base URL of the API. Defaults to
  `https://hiddenprimary.ch/v1`. May also be set with the
  `HIDDENPRIMARY_API_URL` environment variable.
