---
page_title: "map_ids function - verkada"
description: |-
  Maps a list of source Verkada organization UUIDs to target organization UUIDs, omitting unmapped entries.
---

# function: map_ids

Translates a list of source UUIDs through `id_map` and drops any unmapped entries, simplifying cross-org Terraform cloning.

## Example Usage

```terraform
locals {
  target_doors = provider::verkada::map_ids(["door-src-1", "door-src-2"], var.door_id_map)
}
```
