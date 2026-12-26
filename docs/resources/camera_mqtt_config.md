---
page_title: "verkada_camera_mqtt_config Resource - verkada"
subcategory: ""
description: |-
  Manages Object Position MQTT broker configuration for a Verkada camera.
---

# verkada_camera_mqtt_config (Resource)

Manages Object Position MQTT broker configuration for a Verkada camera.

## Example Usage

```terraform
resource "verkada_camera_mqtt_config" "lobby" {
  camera_id        = "<camera_id>"
  broker_host_port = "mqtt.example.com:8883"
  broker_cert      = file("broker-ca.pem")
  client_username  = "verkada-telemetry"
  client_password  = var.mqtt_password
}
```

## Schema

### Required
- `camera_id` (String) Target camera UUID.
- `broker_host_port` (String) MQTT broker `host:port`.
- `broker_cert` (String) PEM certificate for the MQTT broker.

### Optional
- `client_username` (String) MQTT client username.
- `client_password` (String, Sensitive) MQTT client password (write-only in Verkada API).

### Read-Only
- `id` (String) Camera UUID.
