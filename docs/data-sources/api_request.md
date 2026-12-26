---
page_title: "verkada_api_request Data Source - verkada"
subcategory: "Generic / Future-Proof API"
description: |-
  Generic Day-0 data source for calling ANY current or future Verkada Command API read endpoint with automatic cursor pagination.
---

# verkada_api_request (Data Source)

`verkada_api_request` calls any current or future Verkada Command API `GET` (or `POST` search) endpoint immediately, with optional automatic cursor pagination (`paginate = true`).

## Example Usage

```terraform
data "verkada_api_request" "recent_events" {
  path     = "/v2/events"
  paginate = true
  query_params = {
    product_types = "camera,access"
  }
}

locals {
  events = jsondecode(data.verkada_api_request.recent_events.response_json).items
}
```

## Schema

### Required
- `path` (String) API endpoint path (e.g. `/v2/events`).

### Optional
- `method` (String) HTTP method (`GET` or `POST`). Default: `GET`.
- `query_params` (Map of String) Optional query parameters.
- `body` (String) Optional JSON body for `POST` search endpoints.
- `paginate` (Boolean) Automatically follow Verkada `cursor` pagination and merge `items`. Default: `false`.
- `use_audio_key` (Boolean) Authenticate using `audio_api_key`.

### Read-Only
- `response_json` (String) Raw JSON response (decode with `jsondecode()`).
- `item_count` (Number) Count of items in `items` when present.
