variable "tunnel_ca_pem" {
  type        = string
  description = "PEM of the CA certificate that your gateway's server certificate chains to."
}

resource "anthropic_beta_tunnel_certificate" "example_beta_tunnel_certificate" {
  tunnel_id          = anthropic_beta_tunnel.example_beta_tunnel.id
  ca_certificate_pem = var.tunnel_ca_pem

  # When the certificate changes, register the new one before archiving the old one.
  lifecycle {
    create_before_destroy = true
  }
}
