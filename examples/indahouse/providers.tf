terraform {
  required_providers {
    googlehome = {
      source = "tpreviero/googlehome"
    }
  }
}

provider "googlehome" {
  auth_token = var.google_auth_token
  house_id   = var.house_id
}
