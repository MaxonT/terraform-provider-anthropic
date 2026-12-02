// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for a provider block on Amazon Bedrock. They create nothing.
// Run with AWS credentials and:
//
//	TF_ACC=1 TF_ACC_PROVIDER_SETTINGS=<the body of a provider block on bedrock> go test ./internal/ -run TestAccBedrock -v
package internal_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const modelsDataSource = `
data "anthropic_models" "all" {}
`

// The refusal comes after the provider block is configured, so it also shows
// that AWS accepted the credentials and named the pinned account.
func TestAccBedrock_otherTypesAreRefused(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PlatformPreCheck(t, "bedrock") },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      tacc.ProviderConfig(t) + modelsDataSource,
				ExpectError: regexp.MustCompile(`anthropic_models\s+is\s+not\s+available\s+on\s+Amazon\s+Bedrock`),
			},
		},
	})
}

func TestAccBedrock_wrongAccountIsRefused(t *testing.T) {
	tacc.PlatformPreCheck(t, "bedrock")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      tacc.ProviderConfigWith(t, "aws_account_id", "000000000000") + modelsDataSource,
				ExpectError: regexp.MustCompile(`AWS account check failed[\s\S]+credentials\s+belong\s+to\s+account`),
			},
		},
	})
}
