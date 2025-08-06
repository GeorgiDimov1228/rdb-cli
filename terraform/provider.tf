# RDB Provider Configuration
# This will be replaced with actual RDB Terraform provider when available
terraform {
  required_providers {
    rdb = {
      source  = "radibase/rdb"
      version = "~> 1.0"
    }
  }
}

provider "rdb" {
  api_base_url    = var.rdb_api_base_url
  bearer_token    = var.rdb_api_bearer_token
}

