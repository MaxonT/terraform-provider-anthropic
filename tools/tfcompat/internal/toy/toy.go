// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package toy is the test subject for tfcompat: one small framework provider
// with every schema shape a framework provider can have. It is only ever OLD; the
// mutation table in tfcompattest makes each NEW from it. Its Configure dials a
// closed port and its Read handlers fail, so a passing suite also shows that
// tfcompat never lets terraform configure the provider or read anything.
package toy

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func New() provider.Provider { return &toy{} }

type toy struct{}

func (*toy) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "toy"
}

func (*toy) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = pschema.Schema{Attributes: map[string]pschema.Attribute{"endpoint": pschema.StringAttribute{Optional: true}}}
}

// Configure needs the network, as real providers' may: tfcompat must never call it.
func (*toy) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	if _, err := http.Get("http://127.0.0.1:9/"); err != nil {
		resp.Diagnostics.AddError("configure dialed out", err.Error())
	}
}

func (*toy) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return &thing{} }, func() resource.Resource { return &other{} }, func() resource.Resource { return &gauge{} }}
}

func (*toy) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{func() datasource.DataSource { return &lookup{} }}
}

type thing struct{ offline }

func (*thing) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "toy_thing"
}

func (*thing) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	// pick: two optional leaves of which exactly one — only proposing them singly finds a config
	one := []validator.String{stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("p"), path.MatchRelative().AtParent().AtName("q"))}
	// cfg: at least one of inner, keep — so the only config showing inner become required has keep set, inner absent
	oneOf := []validator.String{stringvalidator.AtLeastOneOf(path.MatchRelative().AtParent().AtName("inner"), path.MatchRelative().AtParent().AtName("keep"))}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":     schema.StringAttribute{Computed: true, PlanModifiers: keep},
		"stamp":  schema.StringAttribute{Computed: true, PlanModifiers: keep, Description: "Creation time, an RFC 3339 timestamp."},
		"zone":   schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"name":   schema.StringAttribute{Required: true},
		"color":  schema.StringAttribute{Optional: true},
		"size":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
		"mode":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("fast"), Description: `How it runs. Available values: "fast", "slow", "eco", "burst", "off".`, Validators: []validator.String{stringvalidator.OneOf("fast", "slow", "eco", "burst", "off")}},
		"pick":   schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{"p": schema.StringAttribute{Optional: true, Validators: one}, "q": schema.StringAttribute{Optional: true, Validators: one}}},
		"tier":   schema.StringAttribute{Optional: true, Description: `Available values: "standard".`, Validators: []validator.String{stringvalidator.OneOf("standard")}}, // one valid value: editable only to and from absent
		"status": schema.StringAttribute{Computed: true, PlanModifiers: keep},
		"token":  schema.StringAttribute{Optional: true, Computed: true}, // optional+computed: an edit NEW quietly overrides shows as planned values, not an error
		"secret": schema.StringAttribute{Optional: true, Sensitive: true},
		"cfg": schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{
			"inner": schema.StringAttribute{Optional: true, Validators: oneOf}, "keep": schema.StringAttribute{Optional: true, Validators: oneOf}}},
		"items": schema.ListNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"k": schema.StringAttribute{Required: true}, "v": schema.StringAttribute{Optional: true}}}},
		// Shapes the references must handle: set- and map-nested attributes,
		// collection- and object-typed leaves, a computed nested object, an empty-list default.
		"tags": schema.SetNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"k": schema.StringAttribute{Required: true}, "w": schema.Int64Attribute{Optional: true}}}},
		"by_region": schema.MapNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"v": schema.StringAttribute{Optional: true}}}},
		"ports": schema.ListAttribute{Optional: true, ElementType: types.Int64Type, Validators: []validator.List{listvalidator.SizeAtMost(8)}}, // a size cap OLD only states when a probe oversteps it
		"meta":  schema.ObjectAttribute{Computed: true, AttributeTypes: map[string]attr.Type{"a": types.StringType, "b": types.Int64Type}, PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()}},
		"peers": schema.ListAttribute{Computed: true, ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{"host": types.StringType}}, PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}},
		"usage": schema.SingleNestedAttribute{Computed: true, PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()}, Attributes: map[string]schema.Attribute{
			"calls": schema.Int64Attribute{Computed: true}}},
		"hist": schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{}))},
		// source: a file the plan reads (ModifyPlan), named the way a description names one.
		"source": schema.StringAttribute{Optional: true, Description: "A file whose bytes the plan reads, for example `\"${path.module}/files/notes.txt\"`."},
		// servers: a list of objects with a one-valued member beside free ones, whose rule
		// (ValidateConfig) reports on the list, not the member: a refused pack of member
		// values then names none of them, and each must be asked again alone.
		"servers": schema.ListNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true},
			"type": schema.StringAttribute{Required: true, Description: `Available values: "url".`},
			"url":  schema.StringAttribute{Required: true, Description: "Endpoint URL for the server."}}}},
	}, Blocks: map[string]schema.Block{
		"rule": schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{"port": schema.Int64Attribute{Required: true}}}},
	}}
}

// UpgradeState with no upgraders, as providers often declare it.
func (*thing) UpgradeState(context.Context) map[int64]resource.StateUpgrader { return nil }

// ModifyPlan reads the file source names, as a provider that plans a file's
// hash does: with the file missing, the plan fails.
func (*thing) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var source types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("source"), &source)...)
	if resp.Diagnostics.HasError() || source.IsNull() || source.IsUnknown() {
		return
	}
	if _, err := os.ReadFile(source.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("source"), "Cannot read the source", err.Error())
	}
}

// ValidateConfig holds every server's type to "url", and says so about the
// list as a whole, as a rule about a collection's members may.
func (*thing) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var servers types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("servers"), &servers)...)
	if resp.Diagnostics.HasError() || servers.IsNull() || servers.IsUnknown() {
		return
	}
	for _, e := range servers.Elements() {
		server, ok := e.(types.Object)
		if !ok || server.IsUnknown() {
			continue
		}
		if typ, ok := server.Attributes()["type"].(types.String); ok && !typ.IsUnknown() && typ.ValueString() != "url" {
			resp.Diagnostics.AddAttributeError(path.Root("servers"), "Invalid server type", `Every server's type must be "url".`)
			return
		}
	}
}

type gauge struct{ offline }

func (*gauge) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "toy_gauge"
}

// Schema is every way a provider constrains plain values: enums documented,
// undocumented, long, numeric and case-blind; ranges and length and size
// limits; a validated dynamic. The dictionary alone satisfies almost none of
// them — covering this type is what the probes and OLD's own error messages
// are for.
func (*gauge) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	kinds := make([]string, 14)
	for i := range kinds {
		kinds[i] = fmt.Sprintf("k%d", i+1)
	}
	kindList := ""
	for i, k := range kinds {
		if i > 0 {
			kindList += ", "
		}
		kindList += fmt.Sprintf("%q", k)
	}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":     schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":   schema.StringAttribute{Required: true},
		"shade":  schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.OneOf("red", "green", "blue")}}, // an enum its description never mentions
		"qty":    schema.Int64Attribute{Optional: true, Description: "How many to start: 1, 2, 4 or 8.", Validators: []validator.Int64{int64validator.OneOf(1, 2, 4, 8)}},
		"level":  schema.Int64Attribute{Optional: true, Validators: []validator.Int64{int64validator.Between(1, 100)}},
		"slots":  schema.Int64Attribute{Optional: true}, // free: only a probe far out ever tests it
		"quota":  schema.Int64Attribute{Optional: true, Validators: []validator.Int64{int64validator.AtMost(10)}},
		"ratio":  schema.Float64Attribute{Optional: true, Validators: []validator.Float64{float64validator.Between(0.5, 2.5)}},
		"speed":  schema.StringAttribute{Optional: true, Description: `"standard" or "fast", any case.`, Validators: []validator.String{stringvalidator.OneOfCaseInsensitive("standard", "fast")}},
		"label":  schema.StringAttribute{Optional: true},
		"handle": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(2, 40)}},
		"kind":   schema.StringAttribute{Optional: true, Description: "One of " + kindList + ".", Validators: []validator.String{stringvalidator.OneOf(kinds...)}}, // more values than the old dictionary cap of ten kept
		"features": schema.ListAttribute{Optional: true, ElementType: types.StringType, Description: `Feature flags: "a", "b", "c", "d", "e", "f".`,
			Validators: []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("a", "b", "c", "d", "e", "f"))}},
		"extra": schema.DynamicAttribute{Optional: true, Validators: []validator.Dynamic{Kinds("string", "number")}},
	}}
}

// Kinds is a dynamic-attribute validator in the AllowedSubtypes style: the
// value's underlying kind must be one of those named.
func Kinds(allowed ...string) validator.Dynamic { return kinds(allowed) }

type kinds []string

func (k kinds) Description(context.Context) string {
	return fmt.Sprintf("value must be one of the allowed types: %v", []string(k))
}
func (k kinds) MarkdownDescription(ctx context.Context) string { return k.Description(ctx) }
func (k kinds) ValidateDynamic(ctx context.Context, req validator.DynamicRequest, resp *validator.DynamicResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.IsUnderlyingValueNull() || req.ConfigValue.IsUnderlyingValueUnknown() {
		return
	}
	kind := ""
	switch req.ConfigValue.UnderlyingValue().(type) {
	case types.String:
		kind = "string"
	case types.Number, types.Int64, types.Float64:
		kind = "number"
	case types.Bool:
		kind = "bool"
	case types.List, types.Tuple, types.Set:
		kind = "list"
	case types.Map, types.Object:
		kind = "object"
	}
	for _, a := range k {
		if a == kind {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Value is not one of the allowed types", k.Description(ctx))
}

type other struct{ offline }

func (*other) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "toy_other"
}

func (*other) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	uv := []validator.String{stringvalidator.ExactlyOneOf(path.MatchRoot("u"), path.MatchRoot("v"))}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name": schema.StringAttribute{Required: true},
		"u":    schema.StringAttribute{Optional: true, Validators: uv}, // exactly one of u, v: the
		"v":    schema.StringAttribute{Optional: true, Validators: uv}, // required-only config is refused
		// locked: on by default, so only a state some edit left unlocked can be destroyed.
		"locked": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
	}}
}

// ModifyPlan refuses to destroy what state says is locked, as deletion
// protection does.
func (*other) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.Plan.Raw.IsNull() {
		return
	}
	var locked types.Bool
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("locked"), &locked)...)
	if locked.ValueBool() {
		resp.Diagnostics.AddError("Locked", "unlock it, apply, and destroy it then")
	}
}

// WithVolume is the toy with toy_volume as well. It is a separate provider
// because toy_volume's plan-time rule makes every run search twice, and the rows
// of the toy's own table should not all pay for that.
func WithVolume() provider.Provider { return &withVolume{} }

type withVolume struct{ toy }

func (p *withVolume) Resources(ctx context.Context) []func() resource.Resource {
	return append(p.toy.Resources(ctx), func() resource.Resource { return &volume{} })
}

type volume struct{ offline }

// The name must not sort first among the resource types: provider blocks are
// tried by planning the first type's smallest configuration with each, and OLD
// refuses to plan this type's.
func (*volume) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "toy_volume"
}

// Pages are a set, and each needs exactly one of text and file. Terraform may
// report an error about a set's element on the resource's line, not the page's.
// The search then cannot tell that the page is at fault and tries no other form
// of it, so it only finds a valid page by adding one to an accepted configuration.
func (*volume) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":     schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"label":  schema.StringAttribute{Optional: true},
		"locked": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
	}, Blocks: map[string]schema.Block{
		"page": schema.SetNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{Required: true},
			"text": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("file"))}},
			"file": schema.StringAttribute{Optional: true},
		}}},
	}}
}

// ModifyPlan refuses to create or change a volume with no page, which validate
// lets through, as it must for a block written for an imported volume. And it
// refuses to destroy what state says is locked.
func (*volume) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		var locked types.Bool
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("locked"), &locked)...)
		if locked.ValueBool() {
			resp.Diagnostics.AddError("Locked", "unlock it, apply, and destroy it then")
		}
		return
	}
	var pages types.Set
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("page"), &pages)...)
	if !pages.IsUnknown() && len(pages.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("page"), "No pages", "a volume needs at least one page")
	}
}

// offline is the CRUD every toy resource has: nothing works without a network.
type offline struct{}

func (offline) Create(_ context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("offline", "create")
}
func (offline) Read(_ context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	resp.Diagnostics.AddError("offline", "read")
}
func (offline) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("offline", "update")
}
func (offline) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

type lookup struct{}

func (*lookup) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "toy_thing"
}
func (*lookup) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{Attributes: map[string]dschema.Attribute{
		"name": dschema.StringAttribute{Required: true}, "id": dschema.StringAttribute{Computed: true}, "out": dschema.StringAttribute{Computed: true}}}
}
func (*lookup) Read(_ context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	resp.Diagnostics.AddError("offline", "data source read")
}
