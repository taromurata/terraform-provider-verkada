---
page_title: "map_id function - verkada"
description: |-
  Maps a source Verkada organization UUID to a target organization UUID using an ID map.
---

# function: map_id

Looks up `source_id` in `id_map` and returns the mapped target UUID (or `""` if unmapped).

## Example Usage

```terraform
locals {
  target_camera_id = provider::verkada::map_id("cam-src-1", var.camera_id_map)
}
```
