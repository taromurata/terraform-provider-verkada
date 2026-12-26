---
page_title: "verkada_helix_event_type Resource - verkada"
subcategory: ""
description: |-
  Manages a Verkada Helix custom video-tagging event type schema.
---

# verkada_helix_event_type (Resource)

Manages a Verkada Helix custom video-tagging event type schema.

## Example Usage

```terraform
resource "verkada_helix_event_type" "pos" {
  name = "pos_transaction"
  event_schema = {
    register_id = "string"
    amount_usd  = "float"
    flagged     = "boolean"
  }
}
```

## Schema

### Required
- `name` (String) Event type name (max 40 characters, unique per org).
- `event_schema` (Map of String) Map of attribute name to type (`string`, `boolean`, `integer`, `float`).

### Read-Only
- `id` (String) Verkada `event_type_uid`.
