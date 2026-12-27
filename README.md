# Terraform Provider for Verkada Command

[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-brightgreen.svg)](https://opensource.org/licenses/MPL-2.0)

Community Terraform provider for managing **Verkada Command** organization configuration as code via the official Verkada Command v2 Public API (`apidocs.verkada.com`).

> **Note:** This provider is **not yet published to the HashiCorp Terraform Registry**. To use it today, build and install it locally from source (see [Local Installation & Usage](#local-installation--usage) below).

- **Provider address (local)**: `taromurata/verkada` (`registry.terraform.io/taromurata/verkada`)
- **Plugin Protocol**: Terraform Plugin Framework (Protocol v6)
- **Authentication**: Automatic `POST /token` exchange with 25-minute caching, 401 refresh, 429 exponential backoff, and optional separate Camera Audio API key.

## Built to Stay Current with Verkada Command Updates

Verkada frequently adds new Command API endpoints and fields. Rather than requiring manual per-endpoint releases before you can use a new API, this provider combines **three layers**:

1. **Broad Typed Coverage**: **22 typed CRUD resources**, **23 typed inventory data sources**, and **3 provider-defined HCL functions** covering Core Users, Access Control, Cameras, LPR, People, Helix, Guest, Environment Sensors, and Viewing Stations.
2. **Day-0 Generic Escape Hatch (`verkada_api_resource` & `data "verkada_api_request"`)**: Manage or query **any new Verkada Command API endpoint on the day Verkada launches it** — with automatic `/token` auth, cursor pagination (`paginate = true`), JSON drift detection, and `response_export_values` — without waiting for a provider update.
3. **Automated OpenAPI Spec Sync (`cmd/verkada-gen` + `.github/workflows/api-sync.yml`)**: Crawls `https://apidocs.verkada.com/llms.txt` weekly (or on demand via `make sync-api`), updates [`openapi/verkada-catalog.json`](openapi/verkada-catalog.json), [`openapi/COVERAGE.md`](openapi/COVERAGE.md), and `internal/client/catalog_gen.go`, and automatically opens a PR whenever Verkada ships new endpoints or schema changes.

## Supported Resources (23)

| Category | Resources |
|---|---|
| **Generic / Day-0 (Any Endpoint)** | `verkada_api_resource` |
| **Core & Access Users / Credentials** | `verkada_user`, `verkada_access_user`, `verkada_access_card`, `verkada_access_license_plate`, `verkada_access_mfa_code`, `verkada_access_qr_code` |
| **Access Groups, Levels & Schedules** | `verkada_access_group`, `verkada_access_level`, `verkada_access_schedule_event`, `verkada_exception_calendar`, `verkada_exception_calendar_exception`, `verkada_access_scenario_state` |
| **Cameras, Helix, LPR & People** | `verkada_helix_event_type`, `verkada_helix_event`, `verkada_lpr_license_plate_of_interest`, `verkada_person_of_interest`, `verkada_camera_cloud_backup`, `verkada_camera_audio`, `verkada_camera_mqtt_config` |
| **Guest** | `verkada_guest_deny_list`, `verkada_guest_approved_list_member`, `verkada_guest_event` |

## Supported Data Sources (24)

- **Generic / Day-0**: `verkada_api_request` (supports any GET/POST endpoint + automatic cursor pagination)
- **Inventory & Config**: `verkada_camera_sites`, `verkada_cameras`, `verkada_camera_ptz_presets`, `verkada_occupancy_trends_cameras`, `verkada_operational_dashboards`, `verkada_access_doors`, `verkada_access_users`, `verkada_access_groups`, `verkada_access_levels`, `verkada_exception_calendars`, `verkada_access_scenarios`, `verkada_helix_event_types`, `verkada_lpr_plates_of_interest`, `verkada_lpr_zones`, `verkada_persons_of_interest`, `verkada_people_lists`, `verkada_smart_lists`, `verkada_guest_sites`, `verkada_guest_types`, `verkada_guest_hosts`, `verkada_guest_approved_lists`, `verkada_environment_sensors`, `verkada_viewing_stations`

## Provider-Defined HCL Functions (Terraform 1.8+)

- `provider::verkada::region_url(region)` — maps `us`, `us-oh`, `eu`, `au`, `gov` → official Verkada API URL
- `provider::verkada::map_id(source_id, id_map)` — maps a single source org UUID to a target org UUID
- `provider::verkada::map_ids(source_ids, id_map)` — maps a list of source UUIDs to target UUIDs, omitting unmapped entries

## Day-0 Example (Using a Brand-New Verkada Endpoint Immediately)

```hcl
resource "verkada_api_resource" "new_feature" {
  path          = "/v2/new_product/policies"
  create_method = "POST"
  read_path     = "/v2/new_product/policies/{id}"
  update_method = "PATCH"
  delete_method = "DELETE"
  id_attribute  = "policy_id"

  body = jsonencode({
    name    = "HQ Policy"
    enabled = true
  })

  response_export_values = {
    policy_id = "policy_id"
  }
}

data "verkada_api_request" "events" {
  path     = "/v2/events"
  paginate = true
}
```

## Local Installation & Usage

Because this provider is not yet available on the Terraform Registry, `terraform init` cannot download it automatically. Build and install it locally first using one of the options below.

### Prerequisites

- Go (see `go.mod`)
- Terraform 1.5+ (Terraform 1.8+ for provider-defined HCL functions)

### Option 1: Install to Local Terraform Plugin Directory (Recommended)

```bash
git clone https://github.com/taromurata/terraform-provider-verkada.git
cd terraform-provider-verkada
make install
```

This builds `terraform-provider-verkada` and installs it to `~/.terraform.d/plugins/registry.terraform.io/taromurata/verkada/0.1.0/<os>_<arch>/`.

Then reference the provider in your Terraform configuration and run `terraform init`:

```hcl
terraform {
  required_providers {
    verkada = {
      source  = "taromurata/verkada"
      version = "0.1.0"
    }
  }
}

provider "verkada" {
  # Recommended: supply via VERKADA_API_KEY environment variable
  region = "us"
}
```

### Option 2: Use `dev_overrides` (Provider Development)

For local development without reinstalling on every change, run `make build` and add a `dev_overrides` block to `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/taromurata/verkada" = "/path/to/terraform-provider-verkada"
  }

  direct {}
}
```

With `dev_overrides` configured, skip `terraform init` and run `terraform plan` / `terraform apply` directly.

## Local Development & OpenAPI Sync

```bash
# Build local provider binary
make build

# Build and install to ~/.terraform.d/plugins
make install

# Run full lifecycle & generic API tests
make test

# Re-sync OpenAPI catalog & coverage report from apidocs.verkada.com/llms.txt
make sync-api
```

## Publishing to the HashiCorp Terraform Registry

Maintainer steps for publishing a future release to the Terraform Registry:

1. Push this repo to `github.com/taromurata/terraform-provider-verkada`.
2. Generate a GPG RSA-4096 signing key; upload the public key to https://registry.terraform.io (**User Settings → Signing Keys**) and add `GPG_PRIVATE_KEY` + `PASSPHRASE` to GitHub Actions secrets.
3. Click **Publish → Provider** on Terraform Registry and select `taromurata/terraform-provider-verkada`.
4. Tag and push `v0.1.0`:
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```
   GitHub Actions runs GoReleaser, signs `SHA256SUMS`, uploads multi-platform binaries + `terraform-registry-manifest.json`, and Terraform Registry automatically publishes `taromurata/verkada`.
