terraform {
  required_version = ">= 1.5.0"

  required_providers {
    verkada = {
      source  = "taromurata/verkada"
      version = "~> 0.1"
    }
  }
}

provider "verkada" {
  region = "us"
}

data "verkada_camera_sites" "all" {}
data "verkada_access_doors" "all" {}
data "verkada_cameras" "all" {}

resource "verkada_user" "alice" {
  email          = "alice.tanaka@example.com"
  first_name     = "Alice"
  last_name      = "Tanaka"
  department     = "Security Engineering"
  employee_title = "Lead Security Architect"
}

resource "verkada_access_user" "alice" {
  user_id    = verkada_user.alice.id
  ble_unlock = true
  entry_code = "482910"
}

resource "verkada_access_group" "security_admins" {
  name     = "Security Admins"
  user_ids = [verkada_user.alice.id]
}

resource "verkada_helix_event_type" "pos_sale" {
  name = "pos_transaction"
  event_schema = {
    register_id = "string"
    amount_usd  = "float"
    flagged     = "boolean"
  }
}

resource "verkada_lpr_license_plate_of_interest" "vip" {
  license_plate = "VIP001"
  description   = "Executive shuttle van"
}
