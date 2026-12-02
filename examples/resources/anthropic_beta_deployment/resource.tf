resource "anthropic_beta_deployment" "example_beta_deployment" {
  agent          = { agent = { id = "agent_011CZkYpogX7uDKUyvBTophP" } }
  environment_id = "env_011CZkZ9X2dpNyB7HsEFoRfW"
  initial_events = [
    {
      user_message = {
        content = [
          {
            text = { text = "Compile yesterday's orders into report.md." }
          },
        ]
      }
    },
  ]
  name = "Daily order report"
  schedule = {
    cron = {
      expression = "0 9 * * 1-5"
      timezone   = "America/Los_Angeles"
    }
  }
}
