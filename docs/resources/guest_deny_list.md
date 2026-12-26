---
page_title: "verkada_guest_deny_list Resource - verkada"
subcategory: ""
description: |-
  Manages an organization-wide or site-scoped Verkada Guest Deny List.
---

# verkada_guest_deny_list (Resource)

Manages an organization-wide or site-scoped Verkada Guest Deny List.

## Example Usage

```terraform
resource "verkada_guest_deny_list" "org" {
  entries = [
    {
      first_name    = "Blocked"
      last_name     = "Visitor"
      date_of_birth = "1985-04-12"
      description   = "Policy ban"
    }
  ]
}
```

## Schema

### Required
- `entries` (List of Object) Deny list rows (`first_name`, `last_name`, `date_of_birth`, `description`).

### Optional
- `site_id` (String) Guest site UUID (omit for org-wide deny list).

### Read-Only
- `id` (String) `org` or `site_id`.
