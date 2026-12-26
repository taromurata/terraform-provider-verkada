---
page_title: "verkada_api_resource Resource - verkada"
subcategory: "Generic / Future-Proof API"
description: |-
  Generic Day-0 resource for managing ANY current or future Verkada Command API endpoint without waiting for a provider update.
---

# verkada_api_resource (Resource)

`verkada_api_resource` lets you manage **any current or future Verkada Command API endpoint** immediately on Day 0 — similar to HashiCorp's `azapi_resource` — using the provider's automatic `/token` exchange, 401 refresh, 429 retry handling, and JSON drift detection.

## Example Usage (Future / Unwrapped Endpoint)

```terraform
resource "verkada_api_resource" "future_alarm_policy" {
  path          = "/v2/alarms/policies"
  create_method = "POST"
  read_path     = "/v2/alarms/policies/{id}"
  update_method = "PATCH"
  delete_method = "DELETE"
  id_attribute  = "policy_id"

  body = jsonencode({
    name    = "After-Hours Perimeter"
    enabled = true
    site_id = var.site_id
  })

  response_export_values = {
    policy_id = "policy_id"
    status    = "status"
  }
}

output "policy_status" {
  value = verkada_api_resource.future_alarm_policy.output["status"]
}
```

## Schema

### Required
- `path` (String) Endpoint path for Create (e.g. `/v2/alarms/policies`).

### Optional
- `create_method` (String) HTTP method for Create (`POST`, `PUT`, `PATCH`). Default: `POST`.
- `read_path` (String) Path for Read (supports `{id}` substitution). Defaults to `<path>/{id}` (or `<path>` for `PUT`).
- `read_method` (String) HTTP method for Read. Set `""` for write-only endpoints. Default: `GET`.
- `update_path` (String) Path for Update (supports `{id}`). Defaults to `read_path`.
- `update_method` (String) HTTP method for Update (`PATCH`, `PUT`, `POST`). Default: `PATCH`.
- `delete_path` (String) Path for Delete (supports `{id}`). Defaults to `read_path`.
- `delete_method` (String) HTTP method for Delete. Set `""` if no DELETE endpoint exists. Default: `DELETE`.
- `id_attribute` (String) Dot-path in Create response to extract resource ID (auto-detects `id`, `*_id`, `*_uid` if omitted).
- `body` (String) JSON payload (use `jsonencode({...})`).
- `query_params` (Map of String) Optional query string parameters.
- `use_audio_key` (Boolean) Authenticate using `audio_api_key`. Default: `false`.
- `ignore_drift` (Boolean) Skip reconciling managed `body` keys against remote GET responses. Default: `false`.
- `response_export_values` (Map of String) Map of output alias -> dot-path to extract into `output`.

### Read-Only
- `id` (String) Extracted resource identifier.
- `output` (Map of String) Values extracted per `response_export_values`.
- `response_json` (String) Raw JSON response from the API.
