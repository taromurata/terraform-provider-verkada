---
page_title: "verkada_camera_audio Resource - verkada"
subcategory: ""
description: |-
  Manages audio recording status for a Verkada camera (requires `audio_api_key`).
---

# verkada_camera_audio (Resource)

Manages audio recording status for a Verkada camera (requires `audio_api_key`).

## Example Usage

```terraform
resource "verkada_camera_audio" "lobby" {
  camera_id = "<camera_id>"
  enabled   = true
}
```

## Schema

### Required
- `camera_id` (String) Target camera UUID.
- `enabled` (Boolean) Whether camera audio recording is enabled.

### Read-Only
- `id` (String) Camera UUID.
