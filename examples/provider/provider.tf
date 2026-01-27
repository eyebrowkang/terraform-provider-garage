variable "garage_admin_token" {
  type      = string
  sensitive = true
}

provider "garage" {
  endpoint = "https://garage.example.com"
  token    = var.garage_admin_token
}
