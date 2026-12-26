---
page_title: "verkada_access_doors Data Source - verkada"
subcategory: ""
description: |-
  Lists all Access Control doors in the Verkada Command organization.
---

# verkada_access_doors (Data Source)

Lists all Access Control doors in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_access_doors" "all" {}
```

## Schema

### Read-Only

- `doors` (List of Object) Each item contains: `door_id`, `name`, `site_id`, `site_name`, `acu_name`.
