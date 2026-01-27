resource "garage_bucket" "example" {
  global_alias = "my-bucket"

  quotas = {
    max_size    = 1073741824
    max_objects = 10000
  }

  website = {
    enabled        = true
    index_document = "index.html"
    error_document = "error.html"
  }
}
