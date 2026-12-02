// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// maxPEMLength is the longest ca_certificate_pem that the API accepts.
const maxPEMLength = 8192

// requiresReplaceIfAnotherCertificate replaces the resource when
// ca_certificate_pem holds a certificate other than the registered one. The
// text can differ while the certificate is the same: an import leaves it null,
// and a file's line endings can change. Neither may archive a certificate that
// traffic depends on.
func requiresReplaceIfAnotherCertificate() planmodifier.String {
	const description = "Changing the value to a different certificate replaces the resource."
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			var registered types.String
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("fingerprint"), &registered)...)
			// A value that is unknown until apply has no fingerprint yet.
			configured, ok := fingerprintOf(req.PlanValue.ValueString())
			resp.RequiresReplace = !ok || !strings.EqualFold(configured, registered.ValueString())
		},
		description,
		description,
	)
}

// fingerprintOf returns the fingerprint of the certificate in text, written like
// the `fingerprint` attribute. It reports false unless text is one certificate
// and white space, and no longer than the API accepts: an update in place stores
// the text without sending it, so the API gets no chance to refuse anything
// else in it, such as a key.
func fingerprintOf(text string) (string, bool) {
	block, _ := pem.Decode([]byte(text))
	if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) > 0 || len(text) > maxPEMLength {
		return "", false
	}
	if withoutSpace(text) != withoutSpace(string(pem.EncodeToMemory(block))) {
		return "", false
	}
	sum := sha256.Sum256(block.Bytes)
	return hex.EncodeToString(sum[:]), true
}

func withoutSpace(s string) string {
	return strings.Join(strings.Fields(s), "")
}
