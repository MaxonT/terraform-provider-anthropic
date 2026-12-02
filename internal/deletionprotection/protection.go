// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package deletionprotection is the provider's guard against destroying a
// resource by mistake: a `deletion_protection` attribute that the API knows
// nothing about. While it is on in the prior state, a plan that destroys or
// replaces the resource fails, and Delete refuses without sending a request.
// The prior state decides, so the change that turns protection off cannot be
// the change that destroys the resource, and deleting the resource block does
// not remove the guard.
package deletionprotection

import (
	"context"
	"fmt"
	"strings"

	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const attributeName = "deletion_protection"

// Default is the protection a resource has when its configuration does not set
// the attribute. It is also how a null in state reads: state written before
// the attribute existed holds null until a refresh fills it in.
const Default = true

// IsProtected reports whether the resource that recorded v may not be destroyed.
func IsProtected(v types.Bool) bool {
	if v.IsNull() || v.IsUnknown() {
		return Default
	}
	return v.ValueBool()
}

// NothingElseChanged reports whether a plan matches state in everything but
// this attribute and those in unsent, which no request body holds either. Such
// a plan has nothing to write, so the server rewrites nothing.
func NothingElseChanged(plan, state tftypes.Value, unsent ...string) bool {
	return type_helpers.EqualIgnoringVolatile(plan, state, append(unsent, attributeName)...)
}

// Kind is a resource type that can be protected, as the messages name it.
type Kind struct {
	// Noun names one such resource as it reads in mid-sentence: "workspace".
	Noun string
	// Verb says what destroying one does to it: "archive" or "delete".
	Verb string
	// Loss says, in full sentences, what that costs. Every refusal prints it.
	Loss string
	// AfterImport says, in a full sentence, what follows the import that
	// recovers a deposed object, for a kind where something does.
	AfterImport string
	// WarnUnprotected makes a plan that destroys or replaces an unprotected
	// resource warn, for a kind whose plan does not show all that is lost.
	WarnUnprotected bool
}

// Attribute is the deletion_protection attribute for a resource of this kind.
func (k Kind) Attribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		Description: fmt.Sprintf("Whether Terraform refuses to destroy or replace the %[1]s, which %[3]ss it. Defaults to `%[2]t`. "+
			"To destroy or replace it, set this to `false` and apply that change first.",
			k.Noun, Default, k.Verb),
		Optional:      true,
		Computed:      true,
		PlanModifiers: []planmodifier.Bool{defaultModifier{}},
	}
}

// defaultModifier plans the attribute when the configuration omits it. It is a
// plan modifier, not a schema default, because a schema default would plan an
// update for every resource whose state predates the attribute; here that
// state keeps its null, which already reads as the default, until a refresh
// records the value.
type defaultModifier struct{}

func (defaultModifier) Description(context.Context) string {
	return fmt.Sprintf("Defaults to %t when not configured.", Default)
}

func (m defaultModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (defaultModifier) PlanModifyBool(_ context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	if !req.State.Raw.IsNull() && req.StateValue.IsNull() {
		resp.PlanValue = types.BoolNull()
		return
	}
	resp.PlanValue = types.BoolValue(Default)
}

// CheckPlan fails a plan that destroys a protected resource, so the refusal
// comes before Terraform destroys what depends on it. Such a plan is a destroy,
// or one that sets, changes or removes an argument among fixed, the attributes
// that cannot change in place.
func (k Kind) CheckPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, fixed ...path.Path) {
	if req.State.Raw.IsNull() {
		return
	}
	protected, ok := k.protected(ctx, req, resp)
	if !ok || (!protected && !k.WarnUnprotected) {
		return
	}
	if req.Plan.Raw.IsNull() {
		if protected {
			resp.Diagnostics.AddAttributeError(path.Root(attributeName), k.Summary(), k.destroyRefused())
		} else {
			resp.Diagnostics.AddWarning(k.warning(), k.Loss)
		}
		return
	}
	for _, change := range type_helpers.ChangedFixed(ctx, req, resp, fixed...) {
		p := change.Path
		cause, keep := "%s changes or is not known until apply, and it cannot be changed in place.", revert
		if change.Removed {
			cause = "%s has a value in state and none in the configuration, and it cannot be changed in place."
			// After an import into a configuration without the argument, there is no change to revert.
			keep = fmt.Sprintf("set %s to the value it has in state", p)
		}
		k.checkReplace(ctx, req, resp, p, fmt.Sprintf(cause, p), keep)
		// One refusal fails the plan, so the other changes need none.
		if resp.Diagnostics.HasError() {
			return
		}
	}
}

// CheckReplace is CheckPlan for a replacement that the resource itself decided
// on, for the reason in cause. The cause names what changed and quotes no value:
// Terraform prints a provider's message as it is, and a provider cannot tell
// which values the configuration marks as sensitive.
func (k Kind) CheckReplace(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, at path.Path, cause string) {
	k.checkReplace(ctx, req, resp, at, cause, revert)
}

const revert = "revert the change"

// checkReplace is CheckReplace with the refusal's advice on how to keep the
// resource. Like the cause, keep quotes no value.
func (k Kind) checkReplace(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, at path.Path, cause, keep string) {
	switch protected, ok := k.protected(ctx, req, resp); {
	case !ok:
	case protected:
		resp.Diagnostics.AddAttributeError(at, k.Summary(), k.replaceRefused(cause, keep))
	case k.WarnUnprotected:
		resp.Diagnostics.AddAttributeWarning(at, k.warning(), cause+" "+k.Loss)
	}
}

// protected reads the prior state's protection; ok is false if it cannot.
func (k Kind) protected(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) (protected, ok bool) {
	var protection types.Bool
	diags := req.State.GetAttribute(ctx, path.Root(attributeName), &protection)
	resp.Diagnostics.Append(diags...)
	return IsProtected(protection), !diags.HasError()
}

// Summary is the summary of every refusal.
func (k Kind) Summary() string {
	return strings.ToUpper(k.Noun[:1]) + k.Noun[1:] + " is protected from deletion"
}

// DeleteRefused is Delete's refusal of a protected resource. It covers what no
// plan-time check sees: a replacement that Terraform forces, which a provider
// is not told about.
func (k Kind) DeleteRefused() string {
	return fmt.Sprintf("The %[1]s has deletion_protection on, so Terraform did not %[4]s it and sent no request. %[2]s\n\n"+
		"To let Terraform %[4]s it, set deletion_protection = false, apply that change, "+
		"and then run the destroy or the change again. A forced replacement (`-replace`, `replace_triggered_by`, or a tainted resource) "+
		"%[4]ss the %[1]s in the very apply that would turn protection off, "+
		"so first drop the flag or the trigger, or run `terraform untaint`. %[3]s",
		k.Noun, k.Loss, k.withoutDestroying(), k.Verb)
}

func (k Kind) destroyRefused() string {
	return fmt.Sprintf("This plan destroys the %[1]s, which %[4]ss it, and its deletion_protection is on. %[2]s\n\n"+
		"To let Terraform %[4]s it, set deletion_protection = false, apply that change, and run the destroy again. %[3]s",
		k.Noun, k.Loss, k.withoutDestroying(), k.Verb)
}

func (k Kind) replaceRefused(cause, keep string) string {
	return fmt.Sprintf("%[2]s "+
		"So Terraform replaces the %[1]s: it %[4]ss this one and creates a new one, with a new id. "+
		"The %[1]s's deletion_protection is on. %[3]s\n\n"+
		"To keep the %[1]s, %[5]s. To let Terraform replace it, set deletion_protection = false, "+
		"apply that change on its own, and plan again.", k.Noun, cause, k.Loss, k.Verb, keep)
}

func (k Kind) warning() string {
	return fmt.Sprintf("This plan %ss the %s", k.Verb, k.Noun)
}

// withoutDestroying is the way out for a user who wants Terraform to let go of
// the resource, and for a deposed object: the old object of a forced
// replacement that created the new one first. A provider is not told that an
// object is deposed, so every refusal to destroy says it.
func (k Kind) withoutDestroying() string {
	gerund := strings.TrimSuffix(k.Verb, "e") + "ing"
	way := fmt.Sprintf("To stop managing the %[1]s without %[2]s it, remove it from state instead: "+
		"a `removed` block with `lifecycle { destroy = false }`, or `terraform state rm`.\n\n"+
		"If `terraform show` lists a deposed object for this resource, a forced replacement created the new %[1]s "+
		"before %[2]s the old one (`create_before_destroy`), and the old one was kept. "+
		"Configuration does not reach a deposed object, so turning deletion_protection off cannot release it. "+
		"First note the ids of both objects from `terraform show`: once the resource is removed from state, Terraform no longer holds them. "+
		"Remove the resource from state in one of the two ways above, which %[3]ss nothing, "+
		"and then run `terraform import` with the id of the %[1]s to keep.", k.Noun, gerund, k.Verb)
	if k.AfterImport != "" {
		way += " " + k.AfterImport
	}
	return way
}
