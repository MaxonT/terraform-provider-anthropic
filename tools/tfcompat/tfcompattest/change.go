// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompattest

// A Change is applied by wrapping: the base provider, and each resource or
// data source a change names, is wrapped in a value that forwards every call
// and post-edits the answer. Schemas are plain structs and maps, so "drop an
// attribute" or "add a validator" is an ordinary map edit on the framework's
// own types; behaviour (plan-time rules, provider validation) is a function
// run after the base's own. The edits mutate what the base's Schema method
// returned (maps it left nil are made first), which is safe for any provider
// that builds its schema afresh per call, as framework providers do.
//
// Every resource and data source of NEW is wrapped, named by a change or
// not, so a table's identity case is the standing check that the wrapping is
// invisible to tfcompat for the base at hand. The wrappers forward the
// optional interfaces terraform reaches offline — Configure,
// ConfigValidators, ValidateConfig, ModifyPlan, UpgradeState — and hide the
// rest: resource import, move and identity, which tfcompat never exercises,
// and provider functions, ephemeral and list resources, actions and
// provider_meta, which tfcompat refuses in OLD or writes no witness for. Of
// those only functions are reachable offline; were tfcompat to grow function
// witnesses, every identity case of a provider with functions would say so.

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// Change turns the base provider into NEW. The nil Change is the identity.
type Change []func(*wrapped)

// And composes changes, applied in order.
func (c Change) And(d Change) Change { return append(append(Change{}, c...), d...) }

func (c Change) apply(p provider.Provider) provider.Provider {
	w := &wrapped{Provider: p, resources: map[string]*res{}, dataSources: map[string]*ds{}}
	for _, f := range c {
		f(w)
	}
	return w
}

// try applies the change here and asks the result for every schema, so that
// an edit naming a type the base lacks, or the wrong Go type, fails the case
// at once instead of crashing each provider process NEW is served from.
func (c Change) try(p provider.Provider) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the change does not apply to this provider: %v", r)
		}
	}()
	ctx, np := context.Background(), c.apply(p)
	np.Schema(ctx, provider.SchemaRequest{}, &provider.SchemaResponse{})
	for _, mk := range np.Resources(ctx) {
		mk().Schema(ctx, resource.SchemaRequest{}, &resource.SchemaResponse{})
	}
	for _, mk := range np.DataSources(ctx) {
		mk().Schema(ctx, datasource.SchemaRequest{}, &datasource.SchemaResponse{})
	}
	return nil
}

// ProviderSchema edits the provider's own schema.
func ProviderSchema(edit func(*pschema.Schema)) Change {
	return Change{func(w *wrapped) { w.schema = append(w.schema, edit) }}
}

// ProviderValidate adds a provider-level ValidateConfig rule, run after the base's own.
func ProviderValidate(rule func(context.Context, provider.ValidateConfigRequest, *provider.ValidateConfigResponse)) Change {
	return Change{func(w *wrapped) { w.validate = append(w.validate, rule) }}
}

// DropResource removes a resource type; DropDataSource a data source type.
func DropResource(typ string) Change   { return Change{func(w *wrapped) { w.on(typ).drop = true }} }
func DropDataSource(typ string) Change { return Change{func(w *wrapped) { w.onData(typ).drop = true }} }

// Resource edits a resource type's schema.
func Resource(typ string, edit func(*rschema.Schema)) Change {
	return Change{func(w *wrapped) { r := w.on(typ); r.schema = append(r.schema, edit) }}
}

// ResourcePlan adds a plan-time rule to a resource type, run after its own ModifyPlan.
func ResourcePlan(typ string, rule func(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse)) Change {
	return Change{func(w *wrapped) { r := w.on(typ); r.plan = append(r.plan, rule) }}
}

// ResourceUpgraders gives a resource type this state upgrader table in place of its own.
func ResourceUpgraders(typ string, upgraders map[int64]resource.StateUpgrader) Change {
	return Change{func(w *wrapped) { r := w.on(typ); r.upgraders = upgraders }}
}

// DataSource edits a data source type's schema.
func DataSource(typ string, edit func(*dschema.Schema)) Change {
	return Change{func(w *wrapped) { d := w.onData(typ); d.schema = append(d.schema, edit) }}
}

// Edit changes one attribute (or block) in place, as its concrete type:
//
//	Edit(s.Attributes, "mode", func(a *rschema.StringAttribute) { a.Validators = ... })
func Edit[A, I any](in map[string]I, name string, f func(*A)) {
	a, ok := any(in[name]).(A)
	if !ok {
		panic(fmt.Sprintf("tfcompattest.Edit: %q is %T, not %T", name, in[name], a))
	}
	f(&a)
	in[name] = any(a).(I)
}

// Within returns the attribute map inside the nested attribute or block of a
// resource schema reached by names, for editing in place.
func Within(s *rschema.Schema, names ...string) map[string]rschema.Attribute {
	attrs, blocks := s.Attributes, s.Blocks
	for _, n := range names {
		var next map[string]rschema.Attribute
		var nextBlocks map[string]rschema.Block
		switch a := attrs[n].(type) {
		case rschema.SingleNestedAttribute:
			next = a.Attributes
		case rschema.ListNestedAttribute:
			next = a.NestedObject.Attributes
		case rschema.SetNestedAttribute:
			next = a.NestedObject.Attributes
		case rschema.MapNestedAttribute:
			next = a.NestedObject.Attributes
		case nil:
			switch b := blocks[n].(type) {
			case rschema.SingleNestedBlock:
				next, nextBlocks = b.Attributes, b.Blocks
			case rschema.ListNestedBlock:
				next, nextBlocks = b.NestedObject.Attributes, b.NestedObject.Blocks
			case rschema.SetNestedBlock:
				next, nextBlocks = b.NestedObject.Attributes, b.NestedObject.Blocks
			}
		}
		if next == nil {
			panic(fmt.Sprintf("tfcompattest.Within: no nested attribute or block %q", n))
		}
		attrs, blocks = next, nextBlocks
	}
	return attrs
}

// ---- the wrappers ----

type wrapped struct {
	provider.Provider
	schema      []func(*pschema.Schema)
	validate    []func(context.Context, provider.ValidateConfigRequest, *provider.ValidateConfigResponse)
	resources   map[string]*res
	dataSources map[string]*ds
}

type res struct {
	resource.Resource
	drop      bool
	schema    []func(*rschema.Schema)
	plan      []func(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse)
	upgraders map[int64]resource.StateUpgrader
}

type ds struct {
	datasource.DataSource
	drop   bool
	schema []func(*dschema.Schema)
}

func (w *wrapped) on(typ string) *res {
	if w.resources[typ] == nil {
		w.resources[typ] = &res{}
	}
	return w.resources[typ]
}

func (w *wrapped) onData(typ string) *ds {
	if w.dataSources[typ] == nil {
		w.dataSources[typ] = &ds{}
	}
	return w.dataSources[typ]
}

func (w *wrapped) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	w.Provider.Schema(ctx, req, resp)
	s := &resp.Schema
	for _, f := range w.schema {
		s.Attributes, s.Blocks = made(s.Attributes), made(s.Blocks)
		f(s)
	}
}

// made is m, or an empty map to add to if m is nil.
func made[M ~map[string]V, V any](m M) M {
	if m == nil {
		return M{}
	}
	return m
}

func (w *wrapped) ValidateConfig(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
	if v, ok := w.Provider.(provider.ProviderWithValidateConfig); ok {
		v.ValidateConfig(ctx, req, resp)
	}
	for _, f := range w.validate {
		f(ctx, req, resp)
	}
}

func (w *wrapped) ConfigValidators(ctx context.Context) []provider.ConfigValidator {
	if v, ok := w.Provider.(provider.ProviderWithConfigValidators); ok {
		return v.ConfigValidators(ctx)
	}
	return nil
}

func (w *wrapped) Resources(ctx context.Context) []func() resource.Resource {
	var out []func() resource.Resource
	seen := map[string]bool{}
	p := w.typeName(ctx)
	for _, mk := range w.Provider.Resources(ctx) {
		typ := resourceType(ctx, p, mk())
		seen[typ] = true
		r := w.on(typ)
		if !r.drop {
			out = append(out, func() resource.Resource { c := *r; c.Resource = mk(); return &c })
		}
	}
	for typ := range w.resources {
		if !seen[typ] {
			panic("tfcompattest: the base provider has no resource type " + typ)
		}
	}
	return out
}

func (w *wrapped) DataSources(ctx context.Context) []func() datasource.DataSource {
	var out []func() datasource.DataSource
	seen := map[string]bool{}
	p := w.typeName(ctx)
	for _, mk := range w.Provider.DataSources(ctx) {
		typ := dataSourceType(ctx, p, mk())
		seen[typ] = true
		d := w.onData(typ)
		if !d.drop {
			out = append(out, func() datasource.DataSource { c := *d; c.DataSource = mk(); return &c })
		}
	}
	for typ := range w.dataSources {
		if !seen[typ] {
			panic("tfcompattest: the base provider has no data source type " + typ)
		}
	}
	return out
}

// typeName is the provider's own type name, the prefix the framework hands
// each resource's Metadata (a resource's Metadata usually builds "prefix_x" from it).
func (w *wrapped) typeName(ctx context.Context) string {
	var resp provider.MetadataResponse
	w.Metadata(ctx, provider.MetadataRequest{}, &resp)
	return resp.TypeName
}

func resourceType(ctx context.Context, provider string, r resource.Resource) string {
	var resp resource.MetadataResponse
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: provider}, &resp)
	return resp.TypeName
}

func dataSourceType(ctx context.Context, provider string, d datasource.DataSource) string {
	var resp datasource.MetadataResponse
	d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: provider}, &resp)
	return resp.TypeName
}

func (r *res) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.Resource.Schema(ctx, req, resp)
	s := &resp.Schema
	for _, f := range r.schema {
		s.Attributes, s.Blocks = made(s.Attributes), made(s.Blocks)
		f(s)
	}
}

func (r *res) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if v, ok := r.Resource.(resource.ResourceWithConfigure); ok {
		v.Configure(ctx, req, resp)
	}
}

func (r *res) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	if v, ok := r.Resource.(resource.ResourceWithConfigValidators); ok {
		return v.ConfigValidators(ctx)
	}
	return nil
}

func (r *res) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if v, ok := r.Resource.(resource.ResourceWithValidateConfig); ok {
		v.ValidateConfig(ctx, req, resp)
	}
}

func (r *res) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if v, ok := r.Resource.(resource.ResourceWithModifyPlan); ok {
		v.ModifyPlan(ctx, req, resp)
	}
	for _, f := range r.plan {
		f(ctx, req, resp)
	}
}

func (r *res) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	if r.upgraders != nil {
		return r.upgraders
	}
	if v, ok := r.Resource.(resource.ResourceWithUpgradeState); ok {
		return v.UpgradeState(ctx)
	}
	return nil
}

func (d *ds) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	d.DataSource.Schema(ctx, req, resp)
	s := &resp.Schema
	for _, f := range d.schema {
		s.Attributes, s.Blocks = made(s.Attributes), made(s.Blocks)
		f(s)
	}
}

func (d *ds) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if v, ok := d.DataSource.(datasource.DataSourceWithConfigure); ok {
		v.Configure(ctx, req, resp)
	}
}

func (d *ds) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	if v, ok := d.DataSource.(datasource.DataSourceWithConfigValidators); ok {
		return v.ConfigValidators(ctx)
	}
	return nil
}

func (d *ds) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	if v, ok := d.DataSource.(datasource.DataSourceWithValidateConfig); ok {
		v.ValidateConfig(ctx, req, resp)
	}
}
