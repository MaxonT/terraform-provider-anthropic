// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaDeploymentsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaDeploymentsItemsDataSourceModel] `json:"data,computed"`
}

type BetaDeploymentsDataSourceModel struct {
	AgentID         types.String                                                      `tfsdk:"agent_id" query:"agent_id,optional"`
	CreatedAtGte    timetypes.RFC3339                                                 `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339                                                 `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	IncludeArchived types.Bool                                                        `tfsdk:"include_archived" query:"include_archived,optional"`
	Status          types.String                                                      `tfsdk:"status" query:"status,optional"`
	Betas           customfield.List[types.String]                                    `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                       `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaDeploymentsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaDeploymentsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaDeploymentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaDeploymentListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.AgentID.IsNull() {
		params.AgentID = param.NewOpt(m.AgentID.ValueString())
	}
	if !m.CreatedAtGte.IsNull() {
		mCreatedAtGte, errs := m.CreatedAtGte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtGte = param.NewOpt(mCreatedAtGte)
	}
	if !m.CreatedAtLte.IsNull() {
		mCreatedAtLte, errs := m.CreatedAtLte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtLte = param.NewOpt(mCreatedAtLte)
	}
	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}
	if !m.Status.IsNull() {
		params.Status = anthropic.BetaManagedAgentsDeploymentStatus(m.Status.ValueString())
	}

	return
}

type BetaDeploymentsItemsDataSourceModel struct {
	ID            types.String                                                              `tfsdk:"id" json:"id,computed"`
	Agent         customfield.NestedObject[BetaDeploymentsAgentDataSourceModel]             `tfsdk:"agent" json:"agent,computed"`
	ArchivedAt    timetypes.RFC3339                                                         `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339                                                         `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description   types.String                                                              `tfsdk:"description" json:"description,computed"`
	EnvironmentID types.String                                                              `tfsdk:"environment_id" json:"environment_id,computed"`
	InitialEvents customfield.NestedObjectList[BetaDeploymentsInitialEventsDataSourceModel] `tfsdk:"initial_events" json:"initial_events,computed"`
	Metadata      customfield.Map[types.String]                                             `tfsdk:"metadata" json:"metadata,computed"`
	Name          types.String                                                              `tfsdk:"name" json:"name,computed"`
	PausedReason  customfield.NestedObject[BetaDeploymentsPausedReasonDataSourceModel]      `tfsdk:"paused_reason" json:"paused_reason,computed"`
	Resources     customfield.NestedObjectList[BetaDeploymentsResourcesDataSourceModel]     `tfsdk:"resources" json:"resources,computed"`
	Schedule      customfield.NestedObject[BetaDeploymentsScheduleDataSourceModel]          `tfsdk:"schedule" json:"schedule,computed"`
	Status        types.String                                                              `tfsdk:"status" json:"status,computed"`
	UpdatedAt     timetypes.RFC3339                                                         `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	VaultIDs      customfield.List[types.String]                                            `tfsdk:"vault_ids" json:"vault_ids,computed"`
	Budget        customfield.NestedObject[BetaDeploymentsBudgetDataSourceModel]            `tfsdk:"budget" json:"budget,computed"`
}

type BetaDeploymentsAgentDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaDeploymentsInitialEventsDataSourceModel struct {
	UserMessage       *BetaDeploymentsInitialEventsDataSourceModelUserMessage       `tfsdk:"user_message" json:"user_message,computed"`
	UserDefineOutcome *BetaDeploymentsInitialEventsDataSourceModelUserDefineOutcome `tfsdk:"user_define_outcome" json:"user_define_outcome,computed"`
	SystemMessage     *BetaDeploymentsInitialEventsDataSourceModelSystemMessage     `tfsdk:"system_message" json:"system_message,computed"`
}

type BetaDeploymentsInitialEventsDataSourceModelUserMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentsInitialEventsUserMessageContentDataSourceModel] `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDataSourceModel struct {
	Text     *BetaDeploymentsInitialEventsUserMessageContentDataSourceModelText     `tfsdk:"text" json:"text,computed"`
	Image    *BetaDeploymentsInitialEventsUserMessageContentDataSourceModelImage    `tfsdk:"image" json:"image,computed"`
	Document *BetaDeploymentsInitialEventsUserMessageContentDataSourceModelDocument `tfsdk:"document" json:"document,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDataSourceModelText struct {
	Text types.String `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDataSourceModelImage struct {
	Source customfield.NestedObject[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel struct {
	Base64 *BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelBase64 `tfsdk:"base64" json:"base64,computed"`
	URL    *BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelURL    `tfsdk:"url" json:"url,computed"`
	File   *BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelFile   `tfsdk:"file" json:"file,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,computed"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDataSourceModelDocument struct {
	Source  customfield.NestedObject[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	Context types.String                                                                                          `tfsdk:"context" json:"context,computed"`
	Title   types.String                                                                                          `tfsdk:"title" json:"title,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel struct {
	Base64 *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64 `tfsdk:"base64" json:"base64,computed"`
	Text   *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelText   `tfsdk:"text" json:"text,computed"`
	URL    *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelURL    `tfsdk:"url" json:"url,computed"`
	File   *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelFile   `tfsdk:"file" json:"file,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,computed"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelText struct {
	Data types.String `tfsdk:"data" json:"data,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,computed"`
}

type BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentsInitialEventsDataSourceModelUserDefineOutcome struct {
	Description   types.String                                                                                 `tfsdk:"description" json:"description,computed"`
	Rubric        customfield.NestedObject[BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel] `tfsdk:"rubric" json:"rubric,computed"`
	MaxIterations types.Int64                                                                                  `tfsdk:"max_iterations" json:"max_iterations,computed"`
}

type BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel struct {
	File *BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelFile `tfsdk:"file" json:"file,computed"`
	Text *BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelText `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelText struct {
	Content types.String `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentsInitialEventsDataSourceModelSystemMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel] `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel struct {
	Text *BetaDeploymentsInitialEventsSystemMessageContentDataSourceModelText `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentsInitialEventsSystemMessageContentDataSourceModelText struct {
	Text types.String `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentsPausedReasonDataSourceModel struct {
	Manual *BetaDeploymentsPausedReasonDataSourceModelManual `tfsdk:"manual" json:"manual,computed"`
	Error  *BetaDeploymentsPausedReasonDataSourceModelError  `tfsdk:"error" json:"error,computed"`
}

type BetaDeploymentsPausedReasonDataSourceModelManual struct {
}

type BetaDeploymentsPausedReasonDataSourceModelError struct {
	Error types.String `tfsdk:"error" json:"error,computed,discriminator_only"`
}

type BetaDeploymentsResourcesDataSourceModel struct {
	GitHubRepository *BetaDeploymentsResourcesDataSourceModelGitHubRepository `tfsdk:"github_repository" json:"github_repository,computed"`
	File             *BetaDeploymentsResourcesDataSourceModelFile             `tfsdk:"file" json:"file,computed"`
	MemoryStore      *BetaDeploymentsResourcesDataSourceModelMemoryStore      `tfsdk:"memory_store" json:"memory_store,computed"`
}

type BetaDeploymentsResourcesDataSourceModelGitHubRepository struct {
	URL       types.String                                                                              `tfsdk:"url" json:"url,computed"`
	Checkout  customfield.NestedObject[BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel] `tfsdk:"checkout" json:"checkout,computed"`
	MountPath types.String                                                                              `tfsdk:"mount_path" json:"mount_path,computed"`
}

type BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel struct {
	Branch *BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelBranch `tfsdk:"branch" json:"branch,computed"`
	Commit *BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelCommit `tfsdk:"commit" json:"commit,computed"`
}

type BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelBranch struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelCommit struct {
	Sha types.String `tfsdk:"sha" json:"sha,computed"`
}

type BetaDeploymentsResourcesDataSourceModelFile struct {
	FileID    types.String `tfsdk:"file_id" json:"file_id,computed"`
	MountPath types.String `tfsdk:"mount_path" json:"mount_path,computed"`
}

type BetaDeploymentsResourcesDataSourceModelMemoryStore struct {
	MemoryStoreID types.String `tfsdk:"memory_store_id" json:"memory_store_id,computed"`
	Access        types.String `tfsdk:"access" json:"access,computed"`
	Instructions  types.String `tfsdk:"instructions" json:"instructions,computed"`
}

type BetaDeploymentsScheduleDataSourceModel struct {
	Cron *BetaDeploymentsScheduleDataSourceModelCron `tfsdk:"cron" json:"cron,computed"`
}

type BetaDeploymentsScheduleDataSourceModelCron struct {
	Expression     types.String                        `tfsdk:"expression" json:"expression,computed"`
	Timezone       types.String                        `tfsdk:"timezone" json:"timezone,computed"`
	LastRunAt      timetypes.RFC3339                   `tfsdk:"last_run_at" json:"last_run_at,computed" format:"date-time"`
	UpcomingRunsAt customfield.List[timetypes.RFC3339] `tfsdk:"upcoming_runs_at" json:"upcoming_runs_at,computed"`
}

type BetaDeploymentsBudgetDataSourceModel struct {
	Limit *BetaDeploymentsBudgetDataSourceModelLimit `tfsdk:"limit" json:"limit,computed"`
}

type BetaDeploymentsBudgetDataSourceModelLimit struct {
	MaxListCost customfield.NestedObject[BetaDeploymentsBudgetLimitMaxListCostDataSourceModel] `tfsdk:"max_list_cost" json:"max_list_cost,computed"`
}

type BetaDeploymentsBudgetLimitMaxListCostDataSourceModel struct {
	Amount   types.String `tfsdk:"amount" json:"amount,computed"`
	Currency types.String `tfsdk:"currency" json:"currency,computed"`
}

func (u *BetaDeploymentsInitialEventsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user.message":
		u.UserDefineOutcome = nil
		u.SystemMessage = nil
		if u.UserMessage == nil {
			u.UserMessage = new(BetaDeploymentsInitialEventsDataSourceModelUserMessage)
		}
		return apijson.Unmarshal(raw, u.UserMessage)
	case "user.define_outcome":
		u.UserMessage = nil
		u.SystemMessage = nil
		if u.UserDefineOutcome == nil {
			u.UserDefineOutcome = new(BetaDeploymentsInitialEventsDataSourceModelUserDefineOutcome)
		}
		return apijson.Unmarshal(raw, u.UserDefineOutcome)
	case "system.message":
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		if u.SystemMessage == nil {
			u.SystemMessage = new(BetaDeploymentsInitialEventsDataSourceModelSystemMessage)
		}
		return apijson.Unmarshal(raw, u.SystemMessage)
	default:
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		u.SystemMessage = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.UserMessage != nil:
		return apijson.UnmarshalComputed(raw, u.UserMessage)
	case u.UserDefineOutcome != nil:
		return apijson.UnmarshalComputed(raw, u.UserDefineOutcome)
	case u.SystemMessage != nil:
		return apijson.UnmarshalComputed(raw, u.SystemMessage)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsDataSourceModel](state)
	switch {
	case u.UserMessage != nil:
		return apijson.MarshalVariant(u.UserMessage, prior, "UserMessage", update, "type", "user.message")
	case u.UserDefineOutcome != nil:
		return apijson.MarshalVariant(u.UserDefineOutcome, prior, "UserDefineOutcome", update, "type", "user.define_outcome")
	case u.SystemMessage != nil:
		return apijson.MarshalVariant(u.SystemMessage, prior, "SystemMessage", update, "type", "system.message")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "text":
		u.Image = nil
		u.Document = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentsInitialEventsUserMessageContentDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "image":
		u.Text = nil
		u.Document = nil
		if u.Image == nil {
			u.Image = new(BetaDeploymentsInitialEventsUserMessageContentDataSourceModelImage)
		}
		return apijson.Unmarshal(raw, u.Image)
	case "document":
		u.Text = nil
		u.Image = nil
		if u.Document == nil {
			u.Document = new(BetaDeploymentsInitialEventsUserMessageContentDataSourceModelDocument)
		}
		return apijson.Unmarshal(raw, u.Document)
	default:
		u.Text = nil
		u.Image = nil
		u.Document = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	case u.Image != nil:
		return apijson.UnmarshalComputed(raw, u.Image)
	case u.Document != nil:
		return apijson.UnmarshalComputed(raw, u.Document)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsUserMessageContentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsUserMessageContentDataSourceModel](state)
	switch {
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	case u.Image != nil:
		return apijson.MarshalVariant(u.Image, prior, "Image", update, "type", "image")
	case u.Document != nil:
		return apijson.MarshalVariant(u.Document, prior, "Document", update, "type", "document")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "base64":
		u.URL = nil
		u.File = nil
		if u.Base64 == nil {
			u.Base64 = new(BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "url":
		u.Base64 = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	default:
		u.Base64 = nil
		u.URL = nil
		u.File = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Base64 != nil:
		return apijson.UnmarshalComputed(raw, u.Base64)
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel](state)
	switch {
	case u.Base64 != nil:
		return apijson.MarshalVariant(u.Base64, prior, "Base64", update, "type", "base64")
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "base64":
		u.Text = nil
		u.URL = nil
		u.File = nil
		if u.Base64 == nil {
			u.Base64 = new(BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "text":
		u.Base64 = nil
		u.URL = nil
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "url":
		u.Base64 = nil
		u.Text = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.Text = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	default:
		u.Base64 = nil
		u.Text = nil
		u.URL = nil
		u.File = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Base64 != nil:
		return apijson.UnmarshalComputed(raw, u.Base64)
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel](state)
	switch {
	case u.Base64 != nil:
		return apijson.MarshalVariant(u.Base64, prior, "Base64", update, "type", "base64")
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "media_type", "text/plain", "type", "text")
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "file":
		u.Text = nil
		if u.File == nil {
			u.File = new(BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "text":
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.File = nil
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel](state)
	switch {
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "text":

		if u.Text == nil {
			u.Text = new(BetaDeploymentsInitialEventsSystemMessageContentDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel](state)
	switch {
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsPausedReasonDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "manual":
		u.Error = nil
		if u.Manual == nil {
			u.Manual = new(BetaDeploymentsPausedReasonDataSourceModelManual)
		}
		return apijson.Unmarshal(raw, u.Manual)
	case "error":
		u.Manual = nil
		if u.Error == nil {
			u.Error = new(BetaDeploymentsPausedReasonDataSourceModelError)
		}
		return apijson.Unmarshal(raw, u.Error)
	default:
		u.Manual = nil
		u.Error = nil
	}
	return nil
}

func (u *BetaDeploymentsPausedReasonDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Manual != nil:
		return apijson.UnmarshalComputed(raw, u.Manual)
	case u.Error != nil:
		return apijson.UnmarshalComputed(raw, u.Error)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsPausedReasonDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsPausedReasonDataSourceModel](state)
	switch {
	case u.Manual != nil:
		return apijson.MarshalVariant(u.Manual, prior, "Manual", update, "type", "manual")
	case u.Error != nil:
		return apijson.MarshalVariant(u.Error, prior, "Error", update, "type", "error")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsResourcesDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "github_repository":
		u.File = nil
		u.MemoryStore = nil
		if u.GitHubRepository == nil {
			u.GitHubRepository = new(BetaDeploymentsResourcesDataSourceModelGitHubRepository)
		}
		return apijson.Unmarshal(raw, u.GitHubRepository)
	case "file":
		u.GitHubRepository = nil
		u.MemoryStore = nil
		if u.File == nil {
			u.File = new(BetaDeploymentsResourcesDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "memory_store":
		u.GitHubRepository = nil
		u.File = nil
		if u.MemoryStore == nil {
			u.MemoryStore = new(BetaDeploymentsResourcesDataSourceModelMemoryStore)
		}
		return apijson.Unmarshal(raw, u.MemoryStore)
	default:
		u.GitHubRepository = nil
		u.File = nil
		u.MemoryStore = nil
	}
	return nil
}

func (u *BetaDeploymentsResourcesDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.GitHubRepository != nil:
		return apijson.UnmarshalComputed(raw, u.GitHubRepository)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	case u.MemoryStore != nil:
		return apijson.UnmarshalComputed(raw, u.MemoryStore)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsResourcesDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsResourcesDataSourceModel](state)
	switch {
	case u.GitHubRepository != nil:
		return apijson.MarshalVariant(u.GitHubRepository, prior, "GitHubRepository", update, "type", "github_repository")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	case u.MemoryStore != nil:
		return apijson.MarshalVariant(u.MemoryStore, prior, "MemoryStore", update, "type", "memory_store")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "branch":
		u.Commit = nil
		if u.Branch == nil {
			u.Branch = new(BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelBranch)
		}
		return apijson.Unmarshal(raw, u.Branch)
	case "commit":
		u.Branch = nil
		if u.Commit == nil {
			u.Commit = new(BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelCommit)
		}
		return apijson.Unmarshal(raw, u.Commit)
	default:
		u.Branch = nil
		u.Commit = nil
	}
	return nil
}

func (u *BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Branch != nil:
		return apijson.UnmarshalComputed(raw, u.Branch)
	case u.Commit != nil:
		return apijson.UnmarshalComputed(raw, u.Commit)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel](state)
	switch {
	case u.Branch != nil:
		return apijson.MarshalVariant(u.Branch, prior, "Branch", update, "type", "branch")
	case u.Commit != nil:
		return apijson.MarshalVariant(u.Commit, prior, "Commit", update, "type", "commit")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsScheduleDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "cron":

		if u.Cron == nil {
			u.Cron = new(BetaDeploymentsScheduleDataSourceModelCron)
		}
		return apijson.Unmarshal(raw, u.Cron)
	default:
		u.Cron = nil
	}
	return nil
}

func (u *BetaDeploymentsScheduleDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Cron != nil:
		return apijson.UnmarshalComputed(raw, u.Cron)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsScheduleDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsScheduleDataSourceModel](state)
	switch {
	case u.Cron != nil:
		return apijson.MarshalVariant(u.Cron, prior, "Cron", update, "type", "cron")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentsBudgetDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "limit":

		if u.Limit == nil {
			u.Limit = new(BetaDeploymentsBudgetDataSourceModelLimit)
		}
		return apijson.Unmarshal(raw, u.Limit)
	default:
		u.Limit = nil
	}
	return nil
}

func (u *BetaDeploymentsBudgetDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Limit != nil:
		return apijson.UnmarshalComputed(raw, u.Limit)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentsBudgetDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentsBudgetDataSourceModel](state)
	switch {
	case u.Limit != nil:
		return apijson.MarshalVariant(u.Limit, prior, "Limit", update, "type", "limit")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
