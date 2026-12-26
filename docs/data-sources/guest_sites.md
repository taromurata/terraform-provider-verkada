---
page_title: "verkada_guest_sites Data Source - verkada"
subcategory: ""
description: |-
  Lists all Guest sites in the Verkada Command organization.
---

# verkada_guest_sites (Data Source)

Lists all Guest sites in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_guest_sites" "all" {}
```

## Schema

### Read-Only

- `sites` (List of Object) Each item contains: `site_id`, `site_name`, `org_id`.
