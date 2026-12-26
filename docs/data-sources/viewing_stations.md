---
page_title: "verkada_viewing_stations Data Source - verkada"
subcategory: ""
description: |-
  Lists all Viewing Stations in the Verkada Command organization.
---

# verkada_viewing_stations (Data Source)

Lists all Viewing Stations in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_viewing_stations" "all" {}
```

## Schema

### Read-Only

- `viewing_stations` (List of Object) Each item contains: `device_id`, `name`, `claimed_serial_number`, `last_status`, `site_id`.
