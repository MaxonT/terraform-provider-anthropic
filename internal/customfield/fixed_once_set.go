// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

// FixedOnceSet fails a plan that changes a value that can only be set once. An
// attribute without a value can still get its first one. Leaving the attribute
// out of the configuration plans nothing. A value that is not known until apply
// is judged then, when Terraform plans the resource again.
func FixedOnceSet() planmodifier.String {
	return fixedOnceSet{}
}

type fixedOnceSet struct{}

func (fixedOnceSet) Description(context.Context) string {
	return "This value cannot be changed once it is set."
}

func (m fixedOnceSet) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (fixedOnceSet) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.PlanValue.Equal(req.StateValue) {
		return
	}
	// The message quotes no value: Terraform prints it as it is, and a provider
	// cannot tell which values the configuration marks as sensitive.
	resp.Diagnostics.AddAttributeError(req.Path, fmt.Sprintf("%s cannot be changed once it is set", req.Path), fmt.Sprintf(
		"This value can only be set once, and the resource already has one. "+
			"If you need to change it, delete and recreate the resource.\n\n"+
			"Otherwise, or to run terraform destroy, set %s back to its current value.", req.Path))
}
