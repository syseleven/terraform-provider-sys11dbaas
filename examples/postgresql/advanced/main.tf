provider "sys11dbaas" {
  api_key      = var.api_key
  project      = var.project
  organization = var.org
}

resource "sys11dbaas_database" "db" {
  name        = var.db_name
  description = var.db_description
  application_config = {
    instances = var.db_instances
    password  = var.db_password
    type      = var.db_type
    version   = var.db_version
    scheduled_backups = {
      schedule = {
        hour = var.db_backup_hour
      }
    }
    public_networking = {
      enabled       = true
      allowed_cidrs = var.allowed_public_networking_cidrs
    }
  }
  service_config = {
    disksize = var.db_disk_size
    flavor   = var.db_flavor
    region   = var.region
  }
}
