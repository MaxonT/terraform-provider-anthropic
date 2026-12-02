// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_tunnel and its two data sources. Run with
//
//	TF_ACC=1 TF_ACC_TUNNELS=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<federation-profile> go test ./internal/services/beta_tunnel/ -run TestAccTunnel -v
//
// The profile's federation rule needs the scope `workspace:manage_tunnels` or
// `org:admin`, and the organization must have tunnels enabled.
//
// Destroy archives a tunnel, which is permanent. An organization can hold 10
// tunnels that are not archived, and each test needs room for one.
package beta_tunnel_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const tunnelAddr = "anthropic_beta_tunnel.test"

// A tunnel is created, reads back without drift and is found by both data
// sources. The API has no update, so a rename replaces it: the new tunnel has a
// new id and domain, and the old one is archived. The test then imports the
// tunnel by id, destroys it, and finds it among the archived tunnels only.
func TestAccTunnel_roundTrip(t *testing.T) {
	name := "tf-acc-tnl-" + acctest.RandString(8)
	renamed := name + "-renamed"
	var id, domain string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.TunnelPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + tunnelsNamed(name, tunnelAddr),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tunnelAddr, "display_name", name),
					resource.TestMatchResourceAttr(tunnelAddr, "id", regexp.MustCompile(`^tnl_`)),
					resource.TestCheckResourceAttrSet(tunnelAddr, "domain"),
					resource.TestCheckResourceAttrSet(tunnelAddr, "created_at"),
					resource.TestCheckNoResourceAttr(tunnelAddr, "archived_at"),
					resource.TestCheckResourceAttrPair("data.anthropic_beta_tunnel.by_id", "domain", tunnelAddr, "domain"),
					resource.TestCheckResourceAttrPair("data.anthropic_beta_tunnel.by_id", "display_name", tunnelAddr, "display_name"),
					resource.TestCheckOutput("active", "1"),
					resource.TestCheckOutput("archived", "0"),
					func(st *terraform.State) error {
						attributes := st.RootModule().Resources[tunnelAddr].Primary.Attributes
						id, domain = attributes["id"], attributes["domain"]
						return nil
					},
				),
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(name) + tunnelsNamed(name, tunnelAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelConfig(renamed) + tunnelsNamed(name, tunnelAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tunnelAddr, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tunnelAddr, "display_name", renamed),
					resource.TestCheckResourceAttrWith(tunnelAddr, "id", differsFrom(&id)),
					resource.TestCheckResourceAttrWith(tunnelAddr, "domain", differsFrom(&domain)),
					resource.TestCheckOutput("active", "0"),
					resource.TestCheckOutput("archived", "1"),
				),
			},
			{
				ResourceName:      tunnelAddr,
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
			{
				Config:  tacc.ProviderConfig(t) + tunnelConfig(renamed),
				Destroy: true,
			},
			{
				Config: tacc.ProviderConfig(t) + tunnelsNamed(renamed, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckOutput("active", "0"),
					resource.TestCheckOutput("archived", "1"),
				),
			},
		},
	})
}

// differsFrom fails on the value a replaced tunnel had. It takes a pointer
// because an earlier step fills the value in.
func differsFrom(old *string) resource.CheckResourceAttrWithFunc {
	return func(v string) error {
		if v == *old {
			return fmt.Errorf("still %s; a rename must replace the tunnel", v)
		}
		return nil
	}
}

// tunnelConfig turns deletion protection off, so that the harness can destroy
// the tunnel afterwards.
func tunnelConfig(name string) string {
	return `
resource "anthropic_beta_tunnel" "test" {
  display_name        = "` + name + `"
  deletion_protection = false
}

data "anthropic_beta_tunnel" "by_id" {
  tunnel_id = anthropic_beta_tunnel.test.id
}
`
}

// tunnelsNamed outputs how many tunnels of this name are active and how many
// are archived, read after any change to dependsOn.
func tunnelsNamed(name, dependsOn string) string {
	return `
data "anthropic_beta_tunnels" "active" {
  depends_on = [` + dependsOn + `]
}

data "anthropic_beta_tunnels" "all" {
  include_archived = true
  depends_on       = [` + dependsOn + `]
}

output "active" {
  value = length([for t in data.anthropic_beta_tunnels.active.items : t if t.display_name == "` + name + `"])
}

output "archived" {
  value = length([for t in data.anthropic_beta_tunnels.all.items : t if t.display_name == "` + name + `" && t.archived_at != null])
}
`
}

// A tunnel is protected unless its configuration says otherwise: a plan that
// would archive it (a destroy, or the replacement a rename forces) fails without
// touching it, and so does one that turns protection off in the same change.
// Turning protection off on its own updates in place; after that the rename
// replaces the tunnel.
func TestAccTunnel_deletionProtection(t *testing.T) {
	name := "tf-acc-tnl-protected-" + acctest.RandString(8)
	refused := regexp.MustCompile(`Tunnel is protected from deletion`)
	config := func(name, protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_tunnel" "test" {
  display_name = "` + name + `"
  ` + protection + `
}
`
	}
	var tunnelID string
	// The harness cannot destroy a tunnel that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if tunnelID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.Tunnels.Archive(context.Background(), tunnelID, anthropic.BetaTunnelArchiveParams{})
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.TunnelPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(name, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tunnelAddr, "deletion_protection", "true"),
					func(st *terraform.State) error {
						tunnelID = st.RootModule().Resources[tunnelAddr].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      config(name+"-renamed", ""),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config:      config(name, ""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// The state still says protected, so turning protection off
				// cannot ride along with the change that archives the tunnel.
				Config:      config(name+"-renamed", "deletion_protection = false"),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config: config(name, "deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tunnelAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tunnelAddr, "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr(tunnelAddr, "id", &tunnelID),
				),
			},
			{
				Config: config(name+"-renamed", "deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tunnelAddr, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.TestCheckResourceAttrWith(tunnelAddr, "id", differsFrom(&tunnelID)),
			},
		},
	})
}
