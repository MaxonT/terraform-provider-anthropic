// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
)

const (
	workspaceProbePath = "v1/models?limit=1"
	workspaceHeader    = "anthropic-workspace-id"
)

// endpointEnvironment are each platform's endpoint override in the SDKs and the
// CLI. The provider block says where a run acts, and the plan reports that, so a
// run stops rather than follow one or quietly ignore it.
var endpointEnvironment = map[Platform][]string{
	AWS:         {"ANTHROPIC_AWS_BASE_URL"},
	GoogleCloud: {"ANTHROPIC_GOOGLE_CLOUD_BASE_URL"},
	Bedrock:     {"ANTHROPIC_BEDROCK_BASE_URL"},
}

// Settings are the provider block's values for a non-first-party platform.
type Settings struct {
	Platform            Platform
	WorkspaceID         string
	BaseURL             string
	APIKey              string
	AuthToken           string
	AWSRegion           string
	AWSProfile          string
	AWSAccountID        string
	GoogleCloudProject  string
	GoogleCloudLocation string
}

// CheckEndpoint refuses settings that could move the gateway's address, and names
// the attribute at fault when there is one. Like a profile, cloud credentials go
// only where the platform's gateway is.
func (s Settings) CheckEndpoint() (string, error) {
	var attribute string
	var err error
	switch s.Platform {
	case AWS, Bedrock:
		attribute, err = s.checkAWS()
	case GoogleCloud:
		attribute, err = s.checkGoogleCloud()
	}
	if err != nil {
		return attribute, err
	}
	for _, name := range endpointEnvironment[s.Platform] {
		if os.Getenv(name) != "" {
			return "", fmt.Errorf("%s is set. The provider block says where this run acts: unset it", name)
		}
	}
	return "", nil
}

// NewClient builds a client for the platform. The client is a plain
// *anthropic.Client, so resources need no platform branches, but none of the
// first-party environment defaults apply: an exported ANTHROPIC_API_KEY or
// ANTHROPIC_BASE_URL must never reach, or redirect, a gateway request. opts are
// applied ahead of signing, so a signature covers what they change.
func NewClient(ctx context.Context, s Settings, extra ...option.RequestOption) (anthropic.Client, error) {
	// Credential sources keep this context for later token fetches, and
	// Configure's context ends when Configure returns.
	ctx = context.WithoutCancel(ctx)
	var opts []option.RequestOption
	var err error
	switch s.Platform {
	case AWS:
		opts, err = s.awsOptions(ctx, extra)
	case GoogleCloud:
		opts, err = s.googleCloudOptions(ctx, extra)
	case Bedrock:
		opts, err = s.bedrockOptions(ctx, extra)
	default:
		err = fmt.Errorf("no platform client for %q", s.Platform)
	}
	if err != nil {
		return anthropic.Client{}, err
	}
	return anthropic.NewClient(append([]option.RequestOption{option.WithoutEnvironmentDefaults()}, opts...)...), nil
}

// Location names the gateway a block acts through, apart from its workspace. On
// Amazon Bedrock WorkspaceID is the project, and Location includes it, so that a
// block that names another one counts as another location. A request that names
// no project acts in the default one, so a block can start or stop naming that.
func (s Settings) Location() string {
	switch s.Platform {
	case GoogleCloud:
		return s.GoogleCloudProject + "/" + s.googleLocation()
	case Bedrock:
		return s.AWSRegion + "/" + cmp.Or(s.WorkspaceID, defaultBedrockProject)
	}
	return s.AWSRegion
}

// VerifyWorkspace asks the gateway for one cheap read in the block's workspace.
// A workspace_id that names nothing would otherwise make every resource's Read
// answer 404 and drop it from state. A 403 passes: an IAM policy can allow the
// resources of a configuration and not this read.
func VerifyWorkspace(ctx context.Context, client *anthropic.Client, workspaceID string) error {
	var raw *http.Response
	var ignored any
	err := client.Get(ctx, workspaceProbePath, nil, &ignored, option.WithResponseInto(&raw))
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden {
		return nil
	}
	if err != nil {
		return fmt.Errorf("could not reach workspace %s: %w", workspaceID, err)
	}
	if got := raw.Header.Get(workspaceHeader); got != "" && got != workspaceID {
		return fmt.Errorf("the gateway answered for workspace %s, but the provider is pinned to workspace_id = %s", got, workspaceID)
	}
	return nil
}

// IsGatewayURL reports whether a base URL points at a platform gateway.
func IsGatewayURL(raw string) bool {
	host := gatewayHost(raw)
	return logging.IsGoogleGatewayHost(host) || (strings.HasPrefix(host, "aws-external-anthropic.") && strings.HasSuffix(host, ".api.aws"))
}

func gatewayHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
}
