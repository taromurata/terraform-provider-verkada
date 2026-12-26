---
page_title: "verkada_user Resource - verkada"
subcategory: ""
description: |-
  Manages a Verkada Command Core User (`/v2/core/users`).
---

# verkada_user (Resource)

Manages a Verkada Command Core User (`/v2/core/users`).

## Example Usage

```terraform
resource "verkada_user" "alice" {
  email          = "alice.tanaka@example.com"
  first_name     = "Alice"
  last_name      = "Tanaka"
  department     = "Security Engineering"
  employee_title = "Lead Architect"
}
```

## Schema

### Optional
- `external_id` (String) Customer-managed external identifier.
- `email` (String) User email address.
- `first_name` (String) First name.
- `middle_name` (String) Middle name.
- `last_name` (String) Last name.
- `phone` (String) Phone number.
- `company_name` (String) Company name.
- `department` (String) Department name.
- `department_id` (String) Department ID.
- `employee_id` (String) Employee ID.
- `employee_title` (String) Job title.
- `employee_type` (String) Employee type.

### Read-Only
- `id` (String) Verkada `user_id`.
- `active` (Boolean) Whether the user is active.
