// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package external_key

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type ExternalKeyModel struct {
	ID             types.String                    `tfsdk:"id" json:"id,computed"`
	UserProfileID  types.String                    `tfsdk:"user_profile_id" json:"user_profile_id,optional,create_only"`
	ProviderConfig *ExternalKeyProviderConfigModel `tfsdk:"provider_config" json:"provider_config,required"`
	DisplayName    types.String                    `tfsdk:"display_name" json:"display_name,computed_optional"`
	Geo            types.String                    `tfsdk:"geo" json:"geo,computed_optional"`
	Attachment     types.String                    `tfsdk:"attachment" json:"attachment,computed,discriminator_only"`
	CreatedAt      timetypes.RFC3339               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt      timetypes.RFC3339               `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m ExternalKeyModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ExternalKeyModel) MarshalJSONForUpdate(state ExternalKeyModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type ExternalKeyProviderConfigModel struct {
	AWS   *ExternalKeyProviderConfigModelAWS   `tfsdk:"aws" json:"aws,optional"`
	GCP   *ExternalKeyProviderConfigModelGCP   `tfsdk:"gcp" json:"gcp,optional"`
	Azure *ExternalKeyProviderConfigModelAzure `tfsdk:"azure" json:"azure,optional"`
}

type ExternalKeyProviderConfigModelAWS struct {
	KMSARN types.String `tfsdk:"kms_arn" json:"kms_arn,optional"`
	Region types.String `tfsdk:"region" json:"region,computed_optional"`
}

type ExternalKeyProviderConfigModelGCP struct {
	KeyName types.String `tfsdk:"key_name" json:"key_name,optional"`
}

type ExternalKeyProviderConfigModelAzure struct {
	KeyName  types.String `tfsdk:"key_name" json:"key_name,optional"`
	TenantID types.String `tfsdk:"tenant_id" json:"tenant_id,optional"`
	VaultURI types.String `tfsdk:"vault_uri" json:"vault_uri,optional"`
	ClientID types.String `tfsdk:"client_id" json:"client_id,optional"`
}

func (u *ExternalKeyProviderConfigModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws":
		u.GCP = nil
		u.Azure = nil
		if u.AWS == nil {
			u.AWS = new(ExternalKeyProviderConfigModelAWS)
		}
		return apijson.Unmarshal(raw, u.AWS)
	case "gcp":
		u.AWS = nil
		u.Azure = nil
		if u.GCP == nil {
			u.GCP = new(ExternalKeyProviderConfigModelGCP)
		}
		return apijson.Unmarshal(raw, u.GCP)
	case "azure":
		u.AWS = nil
		u.GCP = nil
		if u.Azure == nil {
			u.Azure = new(ExternalKeyProviderConfigModelAzure)
		}
		return apijson.Unmarshal(raw, u.Azure)
	default:
		u.AWS = nil
		u.GCP = nil
		u.Azure = nil
	}
	return nil
}

func (u *ExternalKeyProviderConfigModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWS != nil:
		return apijson.UnmarshalComputed(raw, u.AWS)
	case u.GCP != nil:
		return apijson.UnmarshalComputed(raw, u.GCP)
	case u.Azure != nil:
		return apijson.UnmarshalComputed(raw, u.Azure)
	}
	return u.UnmarshalJSON(raw)
}

func (u ExternalKeyProviderConfigModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[ExternalKeyProviderConfigModel](state)
	switch {
	case u.AWS != nil:
		return apijson.MarshalVariant(u.AWS, prior, "AWS", update, "type", "aws")
	case u.GCP != nil:
		return apijson.MarshalVariant(u.GCP, prior, "GCP", update, "type", "gcp")
	case u.Azure != nil:
		return apijson.MarshalVariant(u.Azure, prior, "Azure", update, "type", "azure")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
