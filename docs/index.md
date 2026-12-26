---
page_title: "Verkada Provider"
description: |-
  Terraform provider for managing Verkada Command organizations via the Verkada v2 Public API.
---

# Verkada Provider

The Verkada provider manages Verkada Command organization configurations as code using the official Verkada Command v2 Public API.

## Example Usage

```terraform
terraform {
  required_providers {
    verkada = {
      source  = "taromurata/verkada"
      version = "~> 0.1"
    }
  }
}

provider "verkada" {
  # Recommended: supply via VERKADA_API_KEY environment variable
  region = "us"
}
```

## Authentication

The provider automatically exchanges your top-level Verkada API Key via `POST /token` for a short-lived 30-minute API token (`x-verkada-auth`) and refreshes it before expiry.

- `VERKADA_API_KEY` — Scoped Verkada Command API key (Read-Write required for managing resources).
- `VERKADA_AUDIO_API_KEY` — Optional separate Camera Audio API key required only for `verkada_camera_audio`.
- `VERKADA_REGION` — Service region (`us`, `us-oh`, `eu`, `au`, `gov`). Defaults to `us`.
- `VERKADA_BASE_URL` — Optional explicit API base URL override.

## Schema

### Optional

- `api_key` (String, Sensitive) Verkada Command API key (falls back to `VERKADA_API_KEY`).
- `audio_api_key` (String, Sensitive) Optional dedicated Camera Audio API key (falls back to `VERKADA_AUDIO_API_KEY`).
- `region` (String) Verkada API service region: `us`, `us-oh`, `eu`, `au`, or `gov` (default: `us`).
- `base_url` (String) Optional explicit API base URL override (falls back to `VERKADA_BASE_URL`).
