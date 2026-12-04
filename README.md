# Datadog Notebook Terraform Provider

> **This is Backupta's fork** of
> [nguyenanhducs/terraform-provider-datadoggo](https://github.com/nguyenanhducs/terraform-provider-datadoggo),
> published so our own stacks can consume it. It is offered as is, with no warranty and no support,
> under the Mozilla Public License 2.0 terms in [LICENSE](LICENSE). See [NOTICE](NOTICE). Not
> affiliated with, endorsed by or sponsored by Datadog, Inc.; "Datadog" is a trademark of
> Datadog, Inc.

The official `DataDog/datadog` Terraform provider exposes most Datadog resources but omits the Notebooks. This provider implements the `datadoggo_notebook` resource so notebooks can be managed as infrastructure-as-code alongside the rest of your Datadog setup.

## Differences from upstream

- **Workload Identity Federation**: `org_uuid` and `cloud_provider_type` (or `DD_ORG_UUID` and
  `DD_CLOUD_PROVIDER_TYPE`) authenticate the run with the cloud identity it already has, instead of
  an API key and an application key. Both are required together, and `aws` is the only cloud
  provider the Datadog client supports today.
- `/api/v1/validate` is skipped under federation: it only checks an API key, which a delegated token
  does not carry, so it answers 403.

Both are offered upstream in
[nguyenanhducs/terraform-provider-datadoggo#68](https://github.com/nguyenanhducs/terraform-provider-datadoggo/pull/68).
Once they land there, this fork has no reason to exist.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- Datadog API key and Application key, or a Workload Identity Federation mapping (see [Differences from upstream](#differences-from-upstream))

## Usage

### Provider configuration

```hcl
terraform {
  required_providers {
    datadoggo = {
      source  = "nguyenanhducs/datadoggo"
      version = "~> 0.1"
    }
  }
}

provider "datadoggo" {
  # Credentials can be omitted if DD_API_KEY and DD_APP_KEY env vars are set.
  api_key = var.datadog_api_key
  app_key = var.datadog_app_key
}
```

### Creating a notebook

```hcl
resource "datadoggo_notebook" "service_runbook" {
  name = "My Service Runbook"
  type = "runbook"

  cells = jsonencode([
    {
      type = "notebook_cells"
      attributes = {
        definition = {
          type = "markdown"
          text = "## Overview\nDescribe your service here."
        }
      }
    }
  ])

  time = {
    live_span = "1h"
  }
}

output "notebook_id" {
  value = datadoggo_notebook.service_runbook.id
}
```

### Importing an existing notebook

```shell
terraform import datadoggo_notebook.example <notebook_id>
```

## Environment variables

| Variable     | Description                                          |
| ------------ | ---------------------------------------------------- |
| `DD_API_KEY` | Datadog API key (alternative to `api_key` in config) |
| `DD_APP_KEY` | Datadog Application key (alternative to `app_key`)   |
| `DD_HOST`    | Datadog API base URL, e.g. `us3.datadoghq.com`       |
| `DD_ORG_UUID` | Datadog organization UUID, for Workload Identity Federation instead of the keys |
| `DD_CLOUD_PROVIDER_TYPE` | Cloud provider whose identity authenticates the run, currently `aws` |

## Resources

| Resource             | Description                                |
| -------------------- | ------------------------------------------ |
| `datadoggo_notebook` | Manages a Datadog Notebook (CRUD + import) |

See [`docs/resources/notebook.md`](docs/resources/notebook.md) for the full schema reference.
