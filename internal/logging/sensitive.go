// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

// authHeaders carry credentials under this API's security schemes; their
// values are always redacted (lower-case names).
var authHeaders = map[string]bool{
	"authorization": true,
}

// sensitiveKeys are the JSON object keys the API spec marks sensitive
// (x-stainless-sensitive) anywhere in the surface this provider manages;
// their values are redacted at any depth of any logged body.
var sensitiveKeys = map[string]bool{
	"access_token":        true,
	"authorization_token": true,
	"client_secret":       true,
	"headers":             true,
	"mcp_server_url":      true,
	"refresh_token":       true,
	"secret_value":        true,
	"signing_secret":      true,
	"token":               true,
	"token_endpoint":      true,
	"url":                 true,
}

// docsLinkPrefixes are the URL prefixes of this API's own documentation. A
// link under one of them is shown in full; every other URL is hidden.
var docsLinkPrefixes = []string{
	"https://docs.claude.com/",
	"https://platform.claude.com/docs/",
}
