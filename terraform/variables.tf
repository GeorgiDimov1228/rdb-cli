# Variables for RDB resources
# Generated from RDB CLI on 2025-08-05 17:01:10

variable "rdb_api_base_url" {
  description = "RDB API base URL"
  type        = string
  default     = "https://box.radibase.com/api"
}

variable "rdb_api_bearer_token" {
  description = "RDB API bearer token"
  type        = string
  sensitive   = true
}

variable "environment" {
  description = "Environment name"
  type        = string
  default     = "production"
}

variable "database_password" {
  description = "Database password"
  type        = string
  sensitive   = true
}

variable "ssh_public_key" {
  description = "Main SSH public key for deployments"
  type        = string
}

variable "backup_ssh_public_key" {
  description = "Backup SSH public key"
  type        = string
}

variable "user_id" {
  description = "RDB user ID"
  type        = number
  default     = 1816
}

