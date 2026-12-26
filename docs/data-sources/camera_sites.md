---
page_title: "verkada_camera_sites Data Source - verkada"
subcategory: ""
description: |-
  Lists all camera sites in the Verkada Command organization.
---

# verkada_camera_sites (Data Source)

Lists all camera sites in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_camera_sites" "all" {}
```

## Schema

### Read-Only

- `sites` (List of Object) Each item contains: `site_id`, `name`, `parent_site_id`, `path`.
