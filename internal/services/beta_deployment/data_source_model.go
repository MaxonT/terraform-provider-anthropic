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

type BetaDeploymentDataSourceModel struct {
	ID            types.String                                                             `tfsdk:"id" path:"deployment_id,computed" json:"id,computed"`
	DeploymentID  types.String                                                             `tfsdk:"deployment_id" path:"deployment_id,optional"`
	Betas         customfield.List[types.String]                                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    timetypes.RFC3339                                                        `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339                                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description   types.String                                                             `tfsdk:"description" json:"description,computed"`
	EnvironmentID types.String                                                             `tfsdk:"environment_id" json:"environment_id,computed"`
	Name          types.String                                                             `tfsdk:"name" json:"name,computed"`
	Status        types.String                                                             `tfsdk:"status" json:"status,computed"`
	UpdatedAt     timetypes.RFC3339                                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata      customfield.Map[types.String]                                            `tfsdk:"metadata" json:"metadata,computed"`
	VaultIDs      customfield.List[types.String]                                           `tfsdk:"vault_ids" json:"vault_ids,computed"`
	Agent         customfield.NestedObject[BetaDeploymentAgentDataSourceModel]             `tfsdk:"agent" json:"agent,computed"`
	Budget        customfield.NestedObject[BetaDeploymentBudgetDataSourceModel]            `tfsdk:"budget" json:"budget,computed"`
	InitialEvents customfield.NestedObjectList[BetaDeploymentInitialEventsDataSourceModel] `tfsdk:"initial_events" json:"initial_events,computed"`
	PausedReason  customfield.NestedObject[BetaDeploymentPausedReasonDataSourceModel]      `tfsdk:"paused_reason" json:"paused_reason,computed"`
	Resources     customfield.NestedObjectList[BetaDeploymentResourcesDataSourceModel]     `tfsdk:"resources" json:"resources,computed"`
	Schedule      customfield.NestedObject[BetaDeploymentScheduleDataSourceModel]          `tfsdk:"schedule" json:"schedule,computed"`
	FindOneBy     *BetaDeploymentFindOneByDataSourceModel                                  `tfsdk:"find_one_by"`
}

func (m *BetaDeploymentDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaDeploymentGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaDeploymentGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

func (m *BetaDeploymentDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaDeploymentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaDeploymentListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.FindOneBy.AgentID.IsNull() {
		params.AgentID = param.NewOpt(m.FindOneBy.AgentID.ValueString())
	}
	if !m.FindOneBy.CreatedAtGte.IsNull() {
		mFindOneByCreatedAtGte, errs := m.FindOneBy.CreatedAtGte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtGte = param.NewOpt(mFindOneByCreatedAtGte)
	}
	if !m.FindOneBy.CreatedAtLte.IsNull() {
		mFindOneByCreatedAtLte, errs := m.FindOneBy.CreatedAtLte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtLte = param.NewOpt(mFindOneByCreatedAtLte)
	}
	if !m.FindOneBy.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.FindOneBy.IncludeArchived.ValueBool())
	}
	if !m.FindOneBy.Status.IsNull() {
		params.Status = anthropic.BetaManagedAgentsDeploymentStatus(m.FindOneBy.Status.ValueString())
	}

	return
}

type BetaDeploymentAgentDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaDeploymentBudgetDataSourceModel struct {
	Limit *BetaDeploymentBudgetDataSourceModelLimit `tfsdk:"limit" json:"limit,computed"`
}

type BetaDeploymentBudgetDataSourceModelLimit struct {
	MaxListCost customfield.NestedObject[BetaDeploymentBudgetLimitMaxListCostDataSourceModel] `tfsdk:"max_list_cost" json:"max_list_cost,computed"`
}

type BetaDeploymentBudgetLimitMaxListCostDataSourceModel struct {
	Amount   types.String `tfsdk:"amount" json:"amount,computed"`
	Currency types.String `tfsdk:"currency" json:"currency,computed"`
}

type BetaDeploymentInitialEventsDataSourceModel struct {
	UserMessage       *BetaDeploymentInitialEventsDataSourceModelUserMessage       `tfsdk:"user_message" json:"user_message,computed"`
	UserDefineOutcome *BetaDeploymentInitialEventsDataSourceModelUserDefineOutcome `tfsdk:"user_define_outcome" json:"user_define_outcome,computed"`
	SystemMessage     *BetaDeploymentInitialEventsDataSourceModelSystemMessage     `tfsdk:"system_message" json:"system_message,computed"`
}

type BetaDeploymentInitialEventsDataSourceModelUserMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentInitialEventsUserMessageContentDataSourceModel] `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDataSourceModel struct {
	Text     *BetaDeploymentInitialEventsUserMessageContentDataSourceModelText     `tfsdk:"text" json:"text,computed"`
	Image    *BetaDeploymentInitialEventsUserMessageContentDataSourceModelImage    `tfsdk:"image" json:"image,computed"`
	Document *BetaDeploymentInitialEventsUserMessageContentDataSourceModelDocument `tfsdk:"document" json:"document,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDataSourceModelText struct {
	Text types.String `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDataSourceModelImage struct {
	Source customfield.NestedObject[BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel struct {
	Base64 *BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelBase64 `tfsdk:"base64" json:"base64,computed"`
	URL    *BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelURL    `tfsdk:"url" json:"url,computed"`
	File   *BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelFile   `tfsdk:"file" json:"file,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,computed"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDataSourceModelDocument struct {
	Source  customfield.NestedObject[BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	Context types.String                                                                                         `tfsdk:"context" json:"context,computed"`
	Title   types.String                                                                                         `tfsdk:"title" json:"title,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel struct {
	Base64 *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64 `tfsdk:"base64" json:"base64,computed"`
	Text   *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelText   `tfsdk:"text" json:"text,computed"`
	URL    *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelURL    `tfsdk:"url" json:"url,computed"`
	File   *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelFile   `tfsdk:"file" json:"file,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,computed"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelText struct {
	Data types.String `tfsdk:"data" json:"data,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,computed"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentInitialEventsDataSourceModelUserDefineOutcome struct {
	Description   types.String                                                                                `tfsdk:"description" json:"description,computed"`
	Rubric        customfield.NestedObject[BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel] `tfsdk:"rubric" json:"rubric,computed"`
	MaxIterations types.Int64                                                                                 `tfsdk:"max_iterations" json:"max_iterations,computed"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel struct {
	File *BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelFile `tfsdk:"file" json:"file,computed"`
	Text *BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelText `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,computed"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelText struct {
	Content types.String `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentInitialEventsDataSourceModelSystemMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentInitialEventsSystemMessageContentDataSourceModel] `tfsdk:"content" json:"content,computed"`
}

type BetaDeploymentInitialEventsSystemMessageContentDataSourceModel struct {
	Text *BetaDeploymentInitialEventsSystemMessageContentDataSourceModelText `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentInitialEventsSystemMessageContentDataSourceModelText struct {
	Text types.String `tfsdk:"text" json:"text,computed"`
}

type BetaDeploymentPausedReasonDataSourceModel struct {
	Manual *BetaDeploymentPausedReasonDataSourceModelManual `tfsdk:"manual" json:"manual,computed"`
	Error  *BetaDeploymentPausedReasonDataSourceModelError  `tfsdk:"error" json:"error,computed"`
}

type BetaDeploymentPausedReasonDataSourceModelManual struct {
}

type BetaDeploymentPausedReasonDataSourceModelError struct {
	Error types.String `tfsdk:"error" json:"error,computed,discriminator_only"`
}

type BetaDeploymentResourcesDataSourceModel struct {
	GitHubRepository *BetaDeploymentResourcesDataSourceModelGitHubRepository `tfsdk:"github_repository" json:"github_repository,computed"`
	File             *BetaDeploymentResourcesDataSourceModelFile             `tfsdk:"file" json:"file,computed"`
	MemoryStore      *BetaDeploymentResourcesDataSourceModelMemoryStore      `tfsdk:"memory_store" json:"memory_store,computed"`
}

type BetaDeploymentResourcesDataSourceModelGitHubRepository struct {
	URL       types.String                                                                             `tfsdk:"url" json:"url,computed"`
	Checkout  customfield.NestedObject[BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel] `tfsdk:"checkout" json:"checkout,computed"`
	MountPath types.String                                                                             `tfsdk:"mount_path" json:"mount_path,computed"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel struct {
	Branch *BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelBranch `tfsdk:"branch" json:"branch,computed"`
	Commit *BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelCommit `tfsdk:"commit" json:"commit,computed"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelBranch struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelCommit struct {
	Sha types.String `tfsdk:"sha" json:"sha,computed"`
}

type BetaDeploymentResourcesDataSourceModelFile struct {
	FileID    types.String `tfsdk:"file_id" json:"file_id,computed"`
	MountPath types.String `tfsdk:"mount_path" json:"mount_path,computed"`
}

type BetaDeploymentResourcesDataSourceModelMemoryStore struct {
	MemoryStoreID types.String `tfsdk:"memory_store_id" json:"memory_store_id,computed"`
	Access        types.String `tfsdk:"access" json:"access,computed"`
	Instructions  types.String `tfsdk:"instructions" json:"instructions,computed"`
}

type BetaDeploymentScheduleDataSourceModel struct {
	Cron *BetaDeploymentScheduleDataSourceModelCron `tfsdk:"cron" json:"cron,computed"`
}

type BetaDeploymentScheduleDataSourceModelCron struct {
	Expression     types.String                        `tfsdk:"expression" json:"expression,computed"`
	Timezone       types.String                        `tfsdk:"timezone" json:"timezone,computed"`
	LastRunAt      timetypes.RFC3339                   `tfsdk:"last_run_at" json:"last_run_at,computed" format:"date-time"`
	UpcomingRunsAt customfield.List[timetypes.RFC3339] `tfsdk:"upcoming_runs_at" json:"upcoming_runs_at,computed"`
}

type BetaDeploymentFindOneByDataSourceModel struct {
	AgentID         types.String      `tfsdk:"agent_id" query:"agent_id,optional"`
	CreatedAtGte    timetypes.RFC3339 `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339 `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	IncludeArchived types.Bool        `tfsdk:"include_archived" query:"include_archived,optional"`
	Status          types.String      `tfsdk:"status" query:"status,optional"`
}

func (u *BetaDeploymentBudgetDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "limit":

		if u.Limit == nil {
			u.Limit = new(BetaDeploymentBudgetDataSourceModelLimit)
		}
		return apijson.Unmarshal(raw, u.Limit)
	default:
		u.Limit = nil
	}
	return nil
}

func (u *BetaDeploymentBudgetDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Limit != nil:
		return apijson.UnmarshalComputed(raw, u.Limit)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentBudgetDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentBudgetDataSourceModel](state)
	switch {
	case u.Limit != nil:
		return apijson.MarshalVariant(u.Limit, prior, "Limit", update, "type", "limit")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.UserMessage = new(BetaDeploymentInitialEventsDataSourceModelUserMessage)
		}
		return apijson.Unmarshal(raw, u.UserMessage)
	case "user.define_outcome":
		u.UserMessage = nil
		u.SystemMessage = nil
		if u.UserDefineOutcome == nil {
			u.UserDefineOutcome = new(BetaDeploymentInitialEventsDataSourceModelUserDefineOutcome)
		}
		return apijson.Unmarshal(raw, u.UserDefineOutcome)
	case "system.message":
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		if u.SystemMessage == nil {
			u.SystemMessage = new(BetaDeploymentInitialEventsDataSourceModelSystemMessage)
		}
		return apijson.Unmarshal(raw, u.SystemMessage)
	default:
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		u.SystemMessage = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentInitialEventsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsDataSourceModel](state)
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

func (u *BetaDeploymentInitialEventsUserMessageContentDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Text = new(BetaDeploymentInitialEventsUserMessageContentDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "image":
		u.Text = nil
		u.Document = nil
		if u.Image == nil {
			u.Image = new(BetaDeploymentInitialEventsUserMessageContentDataSourceModelImage)
		}
		return apijson.Unmarshal(raw, u.Image)
	case "document":
		u.Text = nil
		u.Image = nil
		if u.Document == nil {
			u.Document = new(BetaDeploymentInitialEventsUserMessageContentDataSourceModelDocument)
		}
		return apijson.Unmarshal(raw, u.Document)
	default:
		u.Text = nil
		u.Image = nil
		u.Document = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentInitialEventsUserMessageContentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentDataSourceModel](state)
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

func (u *BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Base64 = new(BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "url":
		u.Base64 = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	default:
		u.Base64 = nil
		u.URL = nil
		u.File = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentImageSourceDataSourceModel](state)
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

func (u *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Base64 = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "text":
		u.Base64 = nil
		u.URL = nil
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "url":
		u.Base64 = nil
		u.Text = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.Text = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModelFile)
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

func (u *BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentDocumentSourceDataSourceModel](state)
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

func (u *BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.File = new(BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "text":
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.File = nil
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserDefineOutcomeRubricDataSourceModel](state)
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

func (u *BetaDeploymentInitialEventsSystemMessageContentDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "text":

		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsSystemMessageContentDataSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsSystemMessageContentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsSystemMessageContentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsSystemMessageContentDataSourceModel](state)
	switch {
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentPausedReasonDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Manual = new(BetaDeploymentPausedReasonDataSourceModelManual)
		}
		return apijson.Unmarshal(raw, u.Manual)
	case "error":
		u.Manual = nil
		if u.Error == nil {
			u.Error = new(BetaDeploymentPausedReasonDataSourceModelError)
		}
		return apijson.Unmarshal(raw, u.Error)
	default:
		u.Manual = nil
		u.Error = nil
	}
	return nil
}

func (u *BetaDeploymentPausedReasonDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentPausedReasonDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentPausedReasonDataSourceModel](state)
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

func (u *BetaDeploymentResourcesDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.GitHubRepository = new(BetaDeploymentResourcesDataSourceModelGitHubRepository)
		}
		return apijson.Unmarshal(raw, u.GitHubRepository)
	case "file":
		u.GitHubRepository = nil
		u.MemoryStore = nil
		if u.File == nil {
			u.File = new(BetaDeploymentResourcesDataSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "memory_store":
		u.GitHubRepository = nil
		u.File = nil
		if u.MemoryStore == nil {
			u.MemoryStore = new(BetaDeploymentResourcesDataSourceModelMemoryStore)
		}
		return apijson.Unmarshal(raw, u.MemoryStore)
	default:
		u.GitHubRepository = nil
		u.File = nil
		u.MemoryStore = nil
	}
	return nil
}

func (u *BetaDeploymentResourcesDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentResourcesDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentResourcesDataSourceModel](state)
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

func (u *BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Branch = new(BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelBranch)
		}
		return apijson.Unmarshal(raw, u.Branch)
	case "commit":
		u.Branch = nil
		if u.Commit == nil {
			u.Commit = new(BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModelCommit)
		}
		return apijson.Unmarshal(raw, u.Commit)
	default:
		u.Branch = nil
		u.Commit = nil
	}
	return nil
}

func (u *BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentResourcesGitHubRepositoryCheckoutDataSourceModel](state)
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

func (u *BetaDeploymentScheduleDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "cron":

		if u.Cron == nil {
			u.Cron = new(BetaDeploymentScheduleDataSourceModelCron)
		}
		return apijson.Unmarshal(raw, u.Cron)
	default:
		u.Cron = nil
	}
	return nil
}

func (u *BetaDeploymentScheduleDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Cron != nil:
		return apijson.UnmarshalComputed(raw, u.Cron)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentScheduleDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentScheduleDataSourceModel](state)
	switch {
	case u.Cron != nil:
		return apijson.MarshalVariant(u.Cron, prior, "Cron", update, "type", "cron")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
