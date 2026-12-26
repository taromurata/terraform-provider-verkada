---
page_title: "verkada_access_user Resource - verkada"
subcategory: ""
description: |-
  Manages Access Control user settings (BLE unlock, keypad entry code, active date range).
---

# verkada_access_user (Resource)

Manages Access Control user settings (BLE unlock, keypad entry code, active date range).

## Example Usage

```terraform
resource "verkada_access_user" "alice" {
  user_id    = verkada_user.alice.id
  ble_unlock = true
  entry_code = "482910"
  start_date = "2026-01-01T00:00:00Z"
}
```

## Schema

### Required
- `user_id` (String) Verkada user ID.

### Optional
- `ble_unlock` (Boolean) Enable Bluetooth unlock (default: `false`).
- `entry_code` (String, Sensitive) 4-16 digit keypad PIN.
- `start_date` (String) RFC 3339 credential start timestamp.
- `end_date` (String) RFC 3339 credential end timestamp.

### Read-Only
- `id` (String) Resource ID (matches `user_id`).
