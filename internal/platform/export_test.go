// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// ServedTypes exposes the served table to the external test package, which can
// import the provider.
func ServedTypes(p Platform) map[string]bool { return served[p] }

// WorkspaceLevelTypes exposes the workspace-level table the same way.
func WorkspaceLevelTypes() map[string]bool { return workspaceLevel }

// OrganizationTokenTypes exposes the takesOrganizationToken table the same way.
func OrganizationTokenTypes() map[string]bool { return takesOrganizationToken }

// Unguarded returns the resource a guard wraps.
func Unguarded(r resource.Resource) resource.Resource { return r.(*guardedResource).Resource }

// SkipPauses makes each pause before a new try return err at once.
func SkipPauses(t *testing.T, err error) {
	saved := sleep
	sleep = func(context.Context, time.Duration) error { return err }
	t.Cleanup(func() { sleep = saved })
}

// TablesFor404s exposes the lagging and refusesWith404 tables.
func TablesFor404s() []map[string]bool { return []map[string]bool{lagging, refusesWith404} }
