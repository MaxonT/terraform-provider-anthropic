resource "anthropic_beta_environment" "example_beta_environment" {
  name = "python-data-analysis"
  config = {
    cloud = {
      networking = {
        limited = {
          allow_package_managers = true
          allowed_hosts          = ["api.example.com"]
        }
      }
      packages = { pip = ["pandas", "numpy"] }
    }
  }
  description = "Python environment with data-analysis packages."
}
