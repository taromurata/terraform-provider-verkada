---
page_title: "verkada_lpr_license_plate_of_interest Resource - verkada"
subcategory: ""
description: |-
  Manages a License Plate of Interest in Verkada Command.
---

# verkada_lpr_license_plate_of_interest (Resource)

Manages a License Plate of Interest in Verkada Command.

## Example Usage

```terraform
resource "verkada_lpr_license_plate_of_interest" "vip" {
  license_plate = "VIP001"
  description   = "Executive shuttle"
}
```

## Schema

### Required
- `license_plate` (String) License plate string (max 11 chars).
- `description` (String) Description label for the plate.

### Read-Only
- `id` (String) License plate identifier.
