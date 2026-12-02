resource "anthropic_external_key" "example_external_key" {
  provider_config = {
    aws = {
      kms_arn = "arn:aws:kms:us-east-1:111122223333:key/abcd1234-5678-90ab-cdef-000011112222"
    }
  }
}
