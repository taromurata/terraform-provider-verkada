---
page_title: "verkada_access_group Resource - verkada"
subcategory: ""
description: |-
  Manages a Verkada Access Group and its member user IDs.
---

# verkada_access_group (Resource)

Manages a Verkada Access Group and its member user IDs.

## Example Usage

```terraform
resource "verkada_access_group" "admins" {
  name     = "Security Admins"
  user_ids = [verkada_user.alice.id]
}
```

## Schema

### Required
- `name` (String) Unique access group name (replacing forces recreation).

### Optional
- `user_ids` (Set of String) Member Verkada user IDs.

### Read-Only
- `id` (String) Verkada `group_id`.
