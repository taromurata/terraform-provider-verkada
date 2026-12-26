---
page_title: "verkada_cameras Data Source - verkada"
subcategory: ""
description: |-
  Lists all cameras in the Verkada Command organization.
---

# verkada_cameras (Data Source)

Lists all cameras in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_cameras" "all" {}
```

## Schema

### Read-Only

- `cameras` (List of Object) Each item contains: `camera_id`, `name`, `model`, `serial`, `site_id`, `site_name`, `status`.
