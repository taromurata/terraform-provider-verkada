---
page_title: "verkada_access_level Resource - verkada"
subcategory: ""
description: |-
  Manages a Verkada Access Level and its weekly schedule windows.
---

# verkada_access_level (Resource)

Manages a Verkada Access Level and its weekly schedule windows.

## Example Usage

```terraform
resource "verkada_access_level" "business_hours" {
  name          = "Business Hours Lobby"
  sites         = ["<site_id>"]
  doors         = ["<door_id>"]
  access_groups = [verkada_access_group.admins.id]
  schedule_events = [
    {
      start_time = "08:00"
      end_time   = "18:00"
      by_day     = ["Monday"]
    }
  ]
}
```

## Schema

### Required
- `name` (String) Access level name.
- `sites` (Set of String) Site UUIDs containing the target doors.
- `doors` (Set of String) Door UUIDs granted access.

### Optional
- `access_groups` (Set of String) Access Group UUIDs assigned to this level.
- `schedule_events` (List of Object) Weekly access windows (`start_time`, `end_time`, `door_status`, `frequency`, `interval`, `by_day`).

### Read-Only
- `id` (String) Verkada `access_level_id`.
