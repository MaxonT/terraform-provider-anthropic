// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for anthropic_external_key on platform = "aws", where a key's
// id is its KMS ARN. Organization-level: run with AWS credentials and
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_PROVIDER_SETTINGS=<the body of a provider block on aws> TF_ACC_EXTERNAL_KEY_ARN=<key arn> go test ./internal/services/external_key/ -run TestAccExternalKey -v
//
// The organization must have customer-managed encryption keys enabled.
package external_key_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const externalKeyAddr = "anthropic_external_key.test"

// The ARN holds a slash and is one segment of every path that names the key, so
// the refresh, the rename and the import each show that it arrives whole. The
// test must never set a workspace's external_key_id to this key: attaching is
// write-once, so the key could never be deleted, and its ARN could not be
// registered by the next run.
func TestAccExternalKey_lifecycle(t *testing.T) {
	arn := os.Getenv("TF_ACC_EXTERNAL_KEY_ARN")
	name := "tf-acc-ekey-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if arn == "" {
				t.Skip("this test needs TF_ACC_EXTERNAL_KEY_ARN set to the ARN of an AWS KMS key that the organization has not registered")
			}
			tacc.PlatformPreCheck(t, "aws")
			tacc.AdminPreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + externalKeyConfig(arn, name),
				Check:  resource.TestCheckResourceAttr(externalKeyAddr, "id", arn),
			},
			{
				Config: tacc.ProviderConfig(t) + externalKeyConfig(arn, name+"-renamed"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(externalKeyAddr, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:      externalKeyAddr,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func externalKeyConfig(arn, name string) string {
	return `
resource "anthropic_external_key" "test" {
  display_name = "` + name + `"
  provider_config = {
    aws = { kms_arn = "` + arn + `" }
  }
}
`
}
