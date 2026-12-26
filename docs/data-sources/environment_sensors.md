---
page_title: "verkada_environment_sensors Data Source - verkada"
subcategory: ""
description: |-
  Lists all environmental sensors in the Verkada Command organization.
---

# verkada_environment_sensors (Data Source)

Lists all environmental sensors in the Verkada Command organization.

## Example Usage

```terraform
data "verkada_environment_sensors" "all" {}
```

## Schema

### Read-Only

- `sensors` (List of Object) Each item contains: `device_id`, `device_name`, `device_serial`, `model`, `is_online`.
