// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/httpclient"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/orgguard"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// gatewayURLWarning explains why a first-party block should not name a gateway:
// resources it creates carry no platform, so setting `platform` later refuses
// them. It stays a warning because such a block worked before `platform` existed.
const gatewayURLWarning = "This URL is an AWS or Google Cloud gateway. Set `platform` before you create resources. Setting it later means removing them from state and importing them again."

// configuredPlatform is the block's platform. An unset platform is first-party,
// which is what every configuration written before platforms existed means.
func (m AnthropicProviderModel) configuredPlatform() platform.Platform {
	if m.Platform.IsNull() {
		return platform.FirstParty
	}
	return platform.Platform(m.Platform.ValueString())
}

type namedSetting struct {
	name  string
	value types.String
}

// isCredential marks api_key and auth_token. Terraform prints the line a message
// points at, and a literal on that line is the credential, so a message that can
// appear while one of them has a value points at the provider block instead.
func (s namedSetting) isCredential() bool { return s.name == "api_key" || s.name == "auth_token" }

// platformRules says which settings each platform needs and refuses. At validate
// time every variable is unknown, so an unknown value satisfies a requirement
// and breaks no refusal. Configure runs the rules again, where a value that is
// still unknown comes from a resource: it is refused now, not partway through an
// apply.
func (m AnthropicProviderModel) platformRules(diags *diag.Diagnostics, configuring bool) {
	aws := []namedSetting{{"aws_region", m.AWSRegion}, {"aws_profile", m.AWSProfile}, {"aws_account_id", m.AWSAccountID}}
	googleCloud := []namedSetting{{"google_cloud_project", m.GoogleCloudProject}, {"google_cloud_location", m.GoogleCloudLocation}}
	var required, refused []namedSetting
	plat := m.configuredPlatform()
	switch plat {
	case platform.AWS:
		required = []namedSetting{{"aws_region", m.AWSRegion}, {"aws_account_id", m.AWSAccountID}, {"workspace_id", m.WorkspaceID}}
		refused = append(googleCloud, namedSetting{"organization_id", m.OrganizationID}, namedSetting{"profile", m.Profile})
		if isSet(m.APIKey) && isSet(m.AuthToken) {
			diags.AddError("Conflicting credentials", "On the AWS gateway, api_key and auth_token both carry the API key. Set only one.")
		}
		if isSet(m.AWSProfile) && (isSet(m.APIKey) || isSet(m.AuthToken)) {
			diags.AddAttributeError(path.Root("aws_profile"), "Conflicting credentials", "aws_profile signs requests with AWS credentials, and api_key and auth_token send a gateway API key. Set one or the other.")
		}
	case platform.GoogleCloud:
		required = []namedSetting{{"google_cloud_project", m.GoogleCloudProject}, {"workspace_id", m.WorkspaceID}}
		refused = append(aws, namedSetting{"organization_id", m.OrganizationID}, namedSetting{"profile", m.Profile}, namedSetting{"api_key", m.APIKey})
	case platform.Bedrock:
		required = []namedSetting{{"aws_region", m.AWSRegion}, {"aws_account_id", m.AWSAccountID}}
		refused = append(googleCloud, namedSetting{"organization_id", m.OrganizationID}, namedSetting{"profile", m.Profile}, namedSetting{"api_key", m.APIKey}, namedSetting{"auth_token", m.AuthToken})
	case platform.FirstParty:
		if m.OrganizationID.IsNull() {
			_, err := orgguard.Resolve("")
			diags.AddAttributeError(path.Root("organization_id"), "Missing or invalid organization_id", err.Error())
		}
		// Two credentials leave it unclear which identity the run acts as. An
		// empty value is no credential, so `api_key = var.key` next to
		// `auth_token = var.token` works while one of the variables is empty. The
		// error names no attribute, because Terraform would print that attribute's
		// line of the configuration, and a literal there is the credential.
		if m.APIKey.ValueString() != "" && m.AuthToken.ValueString() != "" {
			diags.AddError("Conflicting credentials", "This provider block sets both api_key and auth_token. A block authenticates with one credential. Remove one of them.")
		}
		refused = append(aws, googleCloud...)
	default:
		// The attribute's own validator reports a value it does not accept.
		return
	}
	if plat != platform.FirstParty {
		// The block's other settings decide where a platform's requests go.
		refused = append(refused, namedSetting{"base_url", m.BaseURL})
		// Unlike on the first-party API, an empty value would not keep the
		// environment out: it reads as no value, and ambient credentials go instead.
		// The same goes for an empty aws_profile, which names no profile to sign with.
		notEmpty := []namedSetting{{"api_key", m.APIKey}, {"auth_token", m.AuthToken}}
		if plat == platform.AWS || plat == platform.Bedrock {
			notEmpty = append(notEmpty, namedSetting{"aws_profile", m.AWSProfile})
		}
		for _, s := range notEmpty {
			if isSet(s.value) && strings.TrimSpace(s.value.ValueString()) == "" {
				diags.AddAttributeError(path.Root(s.name), "Empty credential", fmt.Sprintf("%s is empty, so this run would act with whatever credentials the machine has. Give it a value or remove it.", s.name))
			}
		}
	}
	for _, s := range required {
		// An empty value would fall through to the SDK's environment fallbacks.
		if s.value.IsNull() || (!s.value.IsUnknown() && strings.TrimSpace(s.value.ValueString()) == "") {
			diags.AddAttributeError(path.Root(s.name), "Missing required setting", fmt.Sprintf("%s is required when the provider uses %s.", s.name, plat.Title()))
		}
	}
	for _, s := range refused {
		if isSet(s.value) || (configuring && s.value.IsUnknown()) {
			summary, detail := "Setting not available on this platform", fmt.Sprintf("%s cannot be set when the provider uses %s.", s.name, plat.Title())
			if s.isCredential() {
				diags.AddError(summary, detail)
			} else {
				diags.AddAttributeError(path.Root(s.name), summary, detail)
			}
		}
	}
}

func isSet(v types.String) bool { return !v.IsNull() && !v.IsUnknown() }

// platformValidator reports platform mistakes at `terraform validate`.
type platformValidator struct{}

var _ provider.ConfigValidator = platformValidator{}

func (platformValidator) Description(context.Context) string {
	return "Checks the settings each platform needs and refuses."
}

func (v platformValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (platformValidator) ValidateProvider(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
	var data AnthropicProviderModel
	if resp.Diagnostics.Append(req.Config.Get(ctx, &data)...); resp.Diagnostics.HasError() {
		return
	}
	if !data.Platform.IsUnknown() {
		data.platformRules(&resp.Diagnostics, false)
	}
}

// configurePlatform is Configure for a block that does not use the first-party
// API. It reads nothing from the first-party environment variables, and every
// value that pins where the run acts has to be known now, because it guards the
// reads that planning makes.
func (p *AnthropicProvider) configurePlatform(ctx context.Context, data AnthropicProviderModel, product httpclient.Product, resp *provider.ConfigureResponse) {
	for _, s := range []namedSetting{
		{"workspace_id", data.WorkspaceID}, {"base_url", data.BaseURL}, {"api_key", data.APIKey}, {"auth_token", data.AuthToken},
		{"aws_region", data.AWSRegion}, {"aws_profile", data.AWSProfile}, {"aws_account_id", data.AWSAccountID},
		{"google_cloud_project", data.GoogleCloudProject}, {"google_cloud_location", data.GoogleCloudLocation},
	} {
		if s.value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root(s.name), s.name+" must be known", s.name+" must be a literal or a value known at plan time.")
			return
		}
	}
	// On Amazon Bedrock workspace_id is a project ID that AWS issues, and no route
	// could check it.
	isWorkspace := data.configuredPlatform() != platform.Bedrock
	workspaceID := data.WorkspaceID.ValueString()
	if isWorkspace {
		resolved, err := orgguard.ResolveWorkspace(workspaceID)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Invalid workspace_id", fmt.Sprintf("workspace_id = %q: expected a workspace id of the form `wrkspc_…`.", workspaceID))
			return
		}
		workspaceID = resolved
	}
	settings := platform.Settings{
		Platform:            data.configuredPlatform(),
		WorkspaceID:         workspaceID,
		APIKey:              data.APIKey.ValueString(),
		AuthToken:           data.AuthToken.ValueString(),
		AWSRegion:           data.AWSRegion.ValueString(),
		AWSProfile:          data.AWSProfile.ValueString(),
		AWSAccountID:        data.AWSAccountID.ValueString(),
		GoogleCloudProject:  data.GoogleCloudProject.ValueString(),
		GoogleCloudLocation: data.GoogleCloudLocation.ValueString(),
	}
	if attribute, err := settings.CheckEndpoint(); err != nil {
		if attribute == "" {
			resp.Diagnostics.AddError("Cannot use this endpoint", err.Error())
		} else {
			resp.Diagnostics.AddAttributeError(path.Root(attribute), "Cannot use this endpoint", err.Error())
		}
		return
	}
	if settings.HasBedrockKey() {
		resp.Diagnostics.AddError("Cannot use an Amazon Bedrock API key", "Claude Managed Agents on Amazon Bedrock doesn't accept an API key, and AWS_BEARER_TOKEN_BEDROCK is set. Unset it to use your AWS credentials.")
		return
	}
	where := fmt.Sprintf("workspace %s of Google Cloud project %s", workspaceID, settings.GoogleCloudProject)
	verifiedAccount := ""
	if settings.Platform != platform.GoogleCloud {
		account, err := platform.VerifyAWSAccount(ctx, settings, p.gatewayTransport)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("aws_account_id"), "AWS account check failed", logging.ErrorDetail(err, nil))
			return
		}
		where = fmt.Sprintf("workspace %s of AWS account %s in %s", workspaceID, account, settings.AWSRegion)
		if account == orgguard.Unchecked {
			where = fmt.Sprintf("workspace %s in %s, on an AWS account nothing has checked", workspaceID, settings.AWSRegion)
		} else {
			verifiedAccount = account
		}
	}
	if settings.Platform == platform.Bedrock {
		account := "an AWS account nothing has checked"
		if verifiedAccount != "" {
			account = "AWS account " + verifiedAccount
		}
		where = fmt.Sprintf("%s in %s, on %s", settings.Platform.Title(), settings.AWSRegion, account)
		if workspaceID != "" {
			where = fmt.Sprintf("project %s of %s", workspaceID, where)
		}
	}
	// The product headers are set in a middleware, not the transport, because a
	// SigV4 signature covers them.
	transport := p.gatewayTransport
	if transport == nil {
		transport = http.DefaultTransport
	}
	transport = ratelimit.Transport(logging.Transport(transport), p.now)
	// Not on a gateway: the first-party rules for a 404 go by a header that it may not send.
	if settings.Platform == platform.Bedrock {
		transport = platform.NoteAnswers(transport)
	}
	client, err := platform.NewClient(ctx, settings,
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			product.Identify(r)
			return next(r)
		}),
	)
	if err != nil {
		resp.Diagnostics.AddError("Cannot create the platform client", logging.ErrorDetail(err, nil))
		return
	}
	data.extendHeaders(&client)
	providerData := &platform.ProviderData{Client: &client, Platform: settings.Platform, AWSAccountID: verifiedAccount, Location: settings.Location()}
	if isWorkspace {
		if err := platform.VerifyWorkspace(ctx, &client, workspaceID); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Workspace check failed", logging.ErrorDetail(err, nil))
			return
		}
		providerData.WorkspaceID = workspaceID
	}
	resp.Diagnostics.AddWarning("Anthropic organization", "This run reads and changes resources in "+where+".")
	resp.DataSourceData = providerData
	resp.ResourceData = providerData
}
