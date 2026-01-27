resource "garage_bucket_key_permission" "example" {
  bucket_id     = garage_bucket.example.id
  access_key_id = garage_access_key.example.id

  permissions = {
    owner = false
    read  = true
    write = true
  }
}
