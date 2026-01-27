# Global alias
resource "garage_bucket_alias" "global" {
  bucket_id    = garage_bucket.example.id
  global_alias = "my-alias"
}

# Local alias
resource "garage_bucket_alias" "local" {
  bucket_id     = garage_bucket.example.id
  local_alias   = "my-local-alias"
  access_key_id = garage_access_key.example.id
}
