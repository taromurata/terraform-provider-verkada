# Terraform Provider for Verkada Command

[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-brightgreen.svg)](https://opensource.org/licenses/MPL-2.0)

Community Terraform provider for managing **Verkada Command** organization configuration as code via the official Verkada Command v2 Public API (`apidocs.verkada.com`).

- **Terraform Registry source**: `taromurata/verkada` (`registry.terraform.io/taromurata/verkada`)
- **Plugin Protocol**: Terraform Plugin Framework (Protocol v6)
- **Authentication**: Automatic `POST /token` exchange using your scoped Verkada Command API key (with 25-minute token caching and optional dedicated Camera Audio API key)

## Supported Resources & Data Sources

### Resources (CRUD)
| Resource | Verkada v2 API | Description |
|---|---|---|
| `verkada_user` | `/v2/core/users` | Organization core users |
| `verkada_access_user` | `/v2/access/users/{id}` | BLE unlock, keypad entry code (PIN), start/end dates |
| `verkada_access_group` | `/v2/access/access_groups` | Access groups and member user IDs |
| `verkada_access_level` | `/v2/access/access_levels` | Access levels (sites, doors, groups, weekly schedule events) |
| `verkada_exception_calendar` | `/v2/access/exception_calendars` | Door exception calendars & recurring holidays |
| `verkada_helix_event_type` | `/v2/cameras/helix/event_types` | Verkada Helix custom video-tagging event schemas |
| `verkada_lpr_license_plate_of_interest` | `/v2/cameras/lpr/license_plates_of_interest` | LPR watch-list plates |
| `verkada_camera_cloud_backup` | `/v2/cameras/{id}/cloud_backup/settings` | Per-camera cloud backup schedule & quality |
| `verkada_camera_audio` | `/v2/cameras/{id}/audio` | Per-camera audio recording toggle (requires `audio_api_key`) |
| `verkada_camera_mqtt_config` | `/v2/analytics/cameras/{id}/mqtt_configs` | Per-camera Object Position MQTT broker config |
| `verkada_guest_deny_list` | `/v2/guest/deny_lists` | Org-wide or site-scoped Guest deny list |

### Data Sources (Read-Only Inventory)
- `verkada_camera_sites`
- `verkada_cameras`
- `verkada_access_doors`
- `verkada_guest_sites`
- `verkada_environment_sensors`
- `verkada_viewing_stations`

## Usage

```hcl
terraform {
  required_version = ">= 1.5.0"

  required_providers {
    verkada = {
      source  = "taromurata/verkada"
      version = "~> 0.1"
    }
  }
}

provider "verkada" {
  # Or export VERKADA_API_KEY / VERKADA_REGION / VERKADA_AUDIO_API_KEY
  region = "us" # us, us-oh, eu, au, gov
}

resource "verkada_helix_event_type" "pos_sale" {
  name = "pos_transaction"
  event_schema = {
    register_id = "string"
    total_usd   = "float"
    flagged     = "boolean"
  }
}
```

## Local Development

```bash
# Build local provider binary
make build

# Run unit and integration tests (uses local mock Verkada API + terraform CLI)
make test
```

To test the local binary with Terraform before publishing to the Registry, create a `~/.terraformrc` (or set `TF_CLI_CONFIG_FILE`):

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/taromurata/verkada" = "/absolute/path/to/terraform-provider-verkada"
  }
  direct {}
}
```

## Publishing to the HashiCorp Terraform Registry

This repository is pre-configured for official Terraform Registry Community Provider publishing (`.goreleaser.yml`, `terraform-registry-manifest.json`, `.github/workflows/release.yml`, `docs/`):

1. **Create a public GitHub repository** named `taromurata/terraform-provider-verkada` and push this repo:
   ```bash
   git remote add origin git@github.com:taromurata/terraform-provider-verkada.git
   git push -u origin main
   ```
2. **Generate a GPG signing key** (RSA 4096):
   ```bash
   gpg --full-generate-key
   gpg --armor --export <KEY_ID>              # Upload this public key to Terraform Registry
   gpg --armor --export-secret-keys <KEY_ID>  # Add as GitHub secret GPG_PRIVATE_KEY
   ```
3. **Add GitHub Repository Secrets** (`Settings -> Secrets and variables -> Actions`):
   - `GPG_PRIVATE_KEY`: ASCII-armored private key
   - `PASSPHRASE`: GPG key passphrase
4. **Register on HashiCorp Terraform Registry**:
   - Sign in to https://registry.terraform.io with GitHub (`taromurata`).
   - Add your GPG Public Key under **User Settings -> Signing Keys**.
   - Click **Publish -> Provider** and select `taromurata/terraform-provider-verkada`.
5. **Tag and push your first release**:
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```
   GitHub Actions runs GoReleaser, signs `SHA256SUMS`, uploads all platform binaries + `terraform-registry-manifest.json`, and Terraform Registry automatically indexes `taromurata/verkada` `v0.1.0`.
