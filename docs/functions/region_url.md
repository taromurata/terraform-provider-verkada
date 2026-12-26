---
page_title: "region_url function - verkada"
description: |-
  Resolves a Verkada service region code to its official Command API base URL.
---

# function: region_url

Maps a Verkada service region code (`us`, `us-oh`, `eu`, `au`, `gov`) to its HTTPS API base URL.

## Example Usage

```terraform
output "eu_endpoint" {
  value = provider::verkada::region_url("eu") # "https://api.eu.verkada.com"
}
```
