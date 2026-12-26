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
