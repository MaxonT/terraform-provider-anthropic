// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"

	anthropicaws "github.com/anthropics/anthropic-sdk-go/v2/aws"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/orgguard"
	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

const envAWSAPIKey = "ANTHROPIC_AWS_API_KEY"

var (
	awsAccountIDPattern = regexp.MustCompile(`^[0-9]{12}$`)
	// The SDK builds the region into the gateway's URL, so it has to be a name
	// and nothing that could change the host.
	awsRegionPattern = regexp.MustCompile(`^[a-z]{2}(-[a-z]+)+-[0-9]+$`)
)

func (s Settings) checkAWS() (string, error) {
	if !awsRegionPattern.MatchString(s.AWSRegion) {
		return "aws_region", fmt.Errorf("aws_region = %q is not an AWS region name", s.AWSRegion)
	}
	return "", nil
}

func (s Settings) awsOptions(ctx context.Context, extra []option.RequestOption) ([]option.RequestOption, error) {
	client, err := anthropicaws.NewClient(ctx, anthropicaws.ClientConfig{
		APIKey:      s.awsKey(),
		AWSProfile:  s.AWSProfile,
		AWSRegion:   s.AWSRegion,
		WorkspaceID: s.WorkspaceID,
	}, extra...)
	if err != nil {
		return nil, err
	}
	return client.Options, nil
}

func (s Settings) awsKey() string {
	if s.APIKey != "" {
		return s.APIKey
	}
	return s.AuthToken
}

// usesAWSKey mirrors the AWS client's credential order: a key in the block,
// then a named profile, then the key in the environment, then the AWS chain.
func (s Settings) usesAWSKey() bool {
	return s.awsKey() != "" || (s.AWSProfile == "" && os.Getenv(envAWSAPIKey) != "")
}

// checkOneIdentity refuses a named profile next to a key in the environment. On
// the AWS gateway the profile signs and the key is ignored, but a block that
// shows one identity and exports another should not rest on that order.
func (s Settings) checkOneIdentity() error {
	if s.AWSProfile != "" && os.Getenv(envAWSAPIKey) != "" {
		return fmt.Errorf("aws_profile and %[1]s are both set, so it is unclear which identity this run acts as. Unset %[1]s", envAWSAPIKey)
	}
	return nil
}

func (s Settings) loadAWSConfig(ctx context.Context) (awssdk.Config, error) {
	loaders := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(s.AWSRegion)}
	if s.AWSProfile != "" {
		loaders = append(loaders, awsconfig.WithSharedConfigProfile(s.AWSProfile))
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, loaders...)
	if err != nil {
		return awssdk.Config{}, fmt.Errorf("could not load AWS credentials: %w", err)
	}
	return cfg, nil
}

// VerifyAWSAccount pins the configuration to one AWS account, as organization_id
// pins it to one organization on the first-party API. Neither the gateway nor
// Amazon Bedrock has a route that names the organization, so the check asks AWS
// who the credentials are. An API key is not an AWS credential, so nothing can
// check it: on the gateway such a block has to write aws_account_id = "unchecked".
// A nil transport is the default.
func VerifyAWSAccount(ctx context.Context, s Settings, transport http.RoundTripper) (string, error) {
	if s.AWSAccountID == orgguard.Unchecked {
		return orgguard.Unchecked, nil
	}
	want := strings.TrimSpace(s.AWSAccountID)
	if !awsAccountIDPattern.MatchString(want) {
		return "", fmt.Errorf("aws_account_id = %q: expected a 12-digit AWS account id, or %q to turn the check off", s.AWSAccountID, orgguard.Unchecked)
	}
	// Amazon Bedrock takes no API key, so the gateway's key means nothing there.
	if s.Platform == AWS {
		if err := s.checkOneIdentity(); err != nil {
			return "", err
		}
		if s.usesAWSKey() {
			return "", fmt.Errorf("aws_account_id = %s cannot be verified with an API key (api_key, auth_token, or %s). Use AWS credentials, or set aws_account_id = %q", want, envAWSAPIKey, orgguard.Unchecked)
		}
	}
	cfg, err := s.loadAWSConfig(ctx)
	if err != nil {
		return "", err
	}
	// AWS's own endpoint settings must not be able to answer for the account.
	identity, err := sts.NewFromConfig(cfg, func(o *sts.Options) {
		o.BaseEndpoint = awssdk.String(fmt.Sprintf("https://sts.%s.amazonaws.com", s.AWSRegion))
		if transport != nil {
			o.HTTPClient = &http.Client{Transport: transport}
		}
	}).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", fmt.Errorf("could not verify which AWS account the credentials belong to: %w", err)
	}
	if identity.Account == nil || *identity.Account != want {
		got := "an unknown account"
		if identity.Account != nil {
			got = "account " + *identity.Account
		}
		return "", fmt.Errorf("the configured credentials belong to %s, but the provider is pinned to aws_account_id = %s; refusing to plan or apply. Use credentials for that account or update aws_account_id", got, want)
	}
	return want, nil
}
