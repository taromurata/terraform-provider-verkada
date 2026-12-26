---
page_title: "verkada_exception_calendar Resource - verkada"
subcategory: ""
description: |-
  Manages a Verkada Door Exception Calendar.
---

# verkada_exception_calendar (Resource)

Manages a Verkada Door Exception Calendar.

## Example Usage

```terraform
resource "verkada_exception_calendar" "holidays" {
  name  = "National Holidays"
  doors = ["<door_id>"]
  exceptions = [
    {
      date        = "2027-01-01"
      door_status = "locked"
      start_time  = "00:00:00"
      end_time    = "23:59:59"
    }
  ]
}
```

## Schema

### Required
- `name` (String) Exception calendar name.

### Optional
- `doors` (Set of String) Door UUIDs governed by this calendar.
- `exceptions` (List of Object) Door exception definitions (`date`, `door_status`, `all_day_default`, `start_time`, `end_time`, `double_badge`, `first_person_in`, `recurrence_rule`).

### Read-Only
- `id` (String) Verkada `calendar_id`.
