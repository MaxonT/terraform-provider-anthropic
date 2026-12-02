// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	federationIssuer = "anthropic_federation_issuer"
	federationRule   = "anthropic_federation_rule"
	// ruleWorkspace is read by listing its rule's workspaces.
	ruleWorkspace = "anthropic_federation_rule_workspace"
)

// lagging are the types for which the API can answer 404 or old values for a few
// minutes after a write. Taken as final, a 404 makes a plan create the object
// again and a destroy leave it live, and old values make a plan repeat an update.
var lagging = map[string]bool{federationIssuer: true, federationRule: true, ruleWorkspace: true}

// lagWindow is how long after a write such an answer is doubted. It goes by the
// timestamps in state, because the plan or destroy after an apply is another process.
const lagWindow = 10 * time.Minute

// pauses are the waits before each new try. The tries are few because each one
// counts towards the organization's rate limit.
var pauses = []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second}

var sleep = func(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// retryLag runs operation and, on a lagging type, repeats it after each pause
// while stale is true of the latest HTTP status. It keeps the last try's
// diagnostics and returns its status. Repeating is safe: the refused request
// changed nothing, and the requests before it are idempotent.
func retryLag(ctx context.Context, typeName string, diags *diag.Diagnostics, operation func(context.Context), stale func(status int) bool) int {
	ctx, last := watchAnswers(ctx)
	before := len(*diags)
	for try := 0; ; try++ {
		operation(ctx)
		status, _ := last.get(typeName)
		if !lagging[typeName] || try == len(pauses) || !stale(status) {
			return status
		}
		tflog.Debug(ctx, "The API may not show a recent write yet: waiting to try again", map[string]any{"type": typeName, "pause": pauses[try].String()})
		if sleep(ctx, pauses[try]) != nil {
			return status
		}
		*diags = (*diags)[:before]
	}
}

// timeIn returns a timestamp attribute of state, or the zero time if it has none.
func timeIn(ctx context.Context, state tfsdk.State, name string) time.Time {
	var value timetypes.RFC3339
	if state.GetAttribute(ctx, path.Root(name), &value).HasError() || value.IsNull() || value.IsUnknown() {
		return time.Time{}
	}
	at, _ := value.ValueRFC3339Time()
	return at
}

// recent reports whether at is within lagWindow of now, either way, because the
// local clock can be behind the API's.
func recent(at time.Time) bool { return time.Since(at).Abs() < lagWindow }

func recentlyCreated(ctx context.Context, typeName string, state tfsdk.State) bool {
	return lagging[typeName] && recent(timeIn(ctx, state, "created_at"))
}

// wentBack reports whether a read shows an object as it was before a recent
// update that state already holds.
func wentBack(ctx context.Context, typeName string, prior, read tfsdk.State) bool {
	if !lagging[typeName] {
		return false
	}
	was, is := timeIn(ctx, prior, "updated_at"), timeIn(ctx, read, "updated_at")
	return recent(was) && !is.IsZero() && is.Before(was)
}

// parentNotFound reports whether a create failed because the API did not find
// the issuer or rule it refers to, which may have just been created. For a rule
// that is a 400, which only its message tells apart.
func parentNotFound(typeName string, status int, diags diag.Diagnostics) bool {
	switch typeName {
	case ruleWorkspace:
		return status == http.StatusNotFound
	case federationRule:
		return status == http.StatusBadRequest && slices.ContainsFunc(diags.Errors(), func(d diag.Diagnostic) bool { return issuerNotFound.MatchString(d.Detail()) })
	}
	return false
}

var issuerNotFound = regexp.MustCompile(`^\s*issuer\s+fdis_\w+\s+not\s+found\b`)

// notGone returns the error for a read or delete that took a 404 as proof that
// the object is gone when it is no proof, or nil.
func (d *ProviderData) notGone(ctx context.Context, typeName string, status int, isNew bool) diag.Diagnostic {
	switch {
	case status == http.StatusForbidden && refusesWith404[typeName]:
		return diag.NewErrorDiagnostic("Cannot tell whether the resource exists", fmt.Sprintf("The API's \"not found\" can also mean that the credential or organization can't use %s. Check the credential and base_url, and run `terraform state rm` only if the resource is gone.", typeName))
	case status == http.StatusNotFound && isNew:
		return diag.NewErrorDiagnostic("Resource not found yet", fmt.Sprintf("This %s is less than %d minutes old, and the API does not show it yet. Try again later. After %[2]d minutes, Terraform treats it as deleted.", typeName, lagWindow/time.Minute))
	case status == http.StatusNotFound && d != nil && d.Platform == Bedrock:
		// Asked after each 404, because the answer can change during a run.
		if err := bedrockAnswers(ctx, d.Client, typeName); err != nil {
			return diag.NewErrorDiagnostic("Cannot tell whether the resource exists", fmt.Sprintf("Amazon Bedrock answered \"not found\" for this %s, and a list request failed too, so the resource may still exist. Nothing was changed. Check that your AWS account has Claude Managed Agents in aws_region and that the project in workspace_id exists, then try again. Run `terraform state rm` only if the resource is gone.\n\n%s", typeName, logging.ErrorDetail(err, nil)))
		}
	}
	return nil
}
