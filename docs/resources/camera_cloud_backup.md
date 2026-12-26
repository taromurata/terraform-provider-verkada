---
page_title: "verkada_camera_cloud_backup Resource - verkada"
subcategory: ""
description: |-
  Manages Cloud Backup settings for a Verkada camera.
---

# verkada_camera_cloud_backup (Resource)

Manages Cloud Backup settings for a Verkada camera.

## Example Usage

```terraform
resource "verkada_camera_cloud_backup" "lobby" {
  camera_id       = "<camera_id>"
  enabled         = true
  backup_days     = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]
  backup_start    = "00:00:00"
  backup_end      = "24:00:00"
  upload_start    = "01:00:00"
  upload_end      = "05:00:00"
  video_quality   = "HIGH_QUALITY"
  video_to_upload = "MOTION"
}
```

## Schema

### Required
- `camera_id` (String) Target camera UUID.
- `enabled` (Boolean) Whether cloud backup is enabled.
- `backup_days` (Set of String) Full weekday names (e.g. `Monday`).
- `backup_start`, `backup_end` (String) Daily backup time window (`HH:MM:SS`).
- `upload_start`, `upload_end` (String) Daily upload time window (`HH:MM:SS`).
- `video_quality` (String) e.g. `STANDARD_QUALITY` or `HIGH_QUALITY`.
- `video_to_upload` (String) e.g. `MOTION` or `ALL`.

### Read-Only
- `id` (String) Camera UUID.
