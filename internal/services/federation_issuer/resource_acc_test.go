// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_federation_issuer's deletion protection; the
// issuer's round trip is in the federation rule's tests. Organization-level:
// run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/federation_issuer/ -run TestAccFederationIssuer -v
//
// Destroy archives the issuer, which is permanent.
package federation_issuer_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A federation issuer is protected unless its configuration says otherwise:
// destroying it fails without archiving it. Turning protection off on its own
// updates the issuer in place, after which the harness can destroy it.
func TestAccFederationIssuer_deletionProtection(t *testing.T) {
	suffix := acctest.RandString(8)
	refused := regexp.MustCompile(`Federation issuer is protected from deletion`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_federation_issuer" "test" {
  name       = "tf-acc-issuer-protected-` + suffix + `"
  issuer_url = "https://tf-acc-protected-` + suffix + `.example.com"
  ` + protection + `
}
`
	}
	var issuerID string
	// The harness cannot destroy an issuer that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if issuerID != "" {
			client := anthropic.NewClient()
			_, _ = client.Organization.Federation.Issuers.Archive(context.Background(), issuerID)
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_federation_issuer.test", "deletion_protection", "true"),
					func(st *terraform.State) error {
						issuerID = st.RootModule().Resources["anthropic_federation_issuer.test"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      config(""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_issuer.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_federation_issuer.test", "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr("anthropic_federation_issuer.test", "id", &issuerID),
				),
			},
		},
	})
}
