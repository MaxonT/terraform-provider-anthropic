// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaBedrockMemoryModel struct {
	ID               types.String                        `tfsdk:"id" json:"id,computed"`
	MemoryStoreID    types.String                        `tfsdk:"memory_store_id" path:"memory_store_id,required"`
	Content          types.String                        `tfsdk:"content" json:"content,required"`
	Path             types.String                        `tfsdk:"path" json:"path,required"`
	Precondition     *BetaBedrockMemoryPreconditionModel `tfsdk:"precondition" json:"precondition,optional,no_refresh,update_only"`
	Betas            customfield.List[types.String]      `tfsdk:"betas" header:"anthropic-beta,optional"`
	ContentSha256    types.String                        `tfsdk:"content_sha256" json:"content_sha256,computed"`
	ContentSizeBytes types.Int64                         `tfsdk:"content_size_bytes" json:"content_size_bytes,computed"`
	CreatedAt        timetypes.RFC3339                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	MemoryVersionID  types.String                        `tfsdk:"memory_version_id" json:"memory_version_id,computed"`
	UpdatedAt        timetypes.RFC3339                   `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m BetaBedrockMemoryModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaBedrockMemoryModel) MarshalJSONForUpdate(state BetaBedrockMemoryModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaBedrockMemoryPreconditionModel struct {
	ContentSha256 *BetaBedrockMemoryPreconditionModelContentSha256 `tfsdk:"content_sha256" json:"content_sha256,required"`
}

type BetaBedrockMemoryPreconditionModelContentSha256 struct {
	ContentSha256 types.String `tfsdk:"content_sha256" json:"content_sha256,optional"`
}

func (u *BetaBedrockMemoryPreconditionModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "content_sha256":

		if u.ContentSha256 == nil {
			u.ContentSha256 = new(BetaBedrockMemoryPreconditionModelContentSha256)
		}
		return apijson.Unmarshal(raw, u.ContentSha256)
	default:
		u.ContentSha256 = nil
	}
	return nil
}

func (u *BetaBedrockMemoryPreconditionModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.ContentSha256 != nil:
		return apijson.UnmarshalComputed(raw, u.ContentSha256)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockMemoryPreconditionModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockMemoryPreconditionModel](state)
	switch {
	case u.ContentSha256 != nil:
		return apijson.MarshalVariant(u.ContentSha256, prior, "ContentSha256", update, "type", "content_sha256")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
