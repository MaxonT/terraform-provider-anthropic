// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"bytes"
	"encoding/json"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// updateBodies are the request bodies of one update, in the order to send them.
// There are none when the plan changes nothing the API holds, which it would
// refuse as an empty body.
func (r *WorkspaceResource) updateBodies(plan, state WorkspaceModel) ([][]byte, error) {
	if r.platform == platform.AWS {
		return awsUpdateBodies(plan, state)
	}
	body, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		return nil, err
	}
	return [][]byte{body}, nil
}

// awsUpdateBodies keeps to the AWS rule that `tags` must be the only field of an
// update. An ordinary body repeats every field, so only the changed ones go out:
// otherwise a change to `tags` alone would still need a second request. Tags go
// first because they can be changed back if the rest is then refused, unlike a
// write-once field such as `external_key_id`.
func awsUpdateBodies(plan, state WorkspaceModel) ([][]byte, error) {
	planned, err := updateFields(plan, state)
	if err != nil {
		return nil, err
	}
	current, err := updateFields(state, state)
	if err != nil {
		return nil, err
	}
	tags := map[string]json.RawMessage{}
	rest := map[string]json.RawMessage{}
	for name, value := range planned {
		switch {
		case bytes.Equal(value, current[name]):
		case name == "tags":
			tags[name] = value
		default:
			rest[name] = value
		}
	}
	var bodies [][]byte
	for _, fields := range []map[string]json.RawMessage{tags, rest} {
		if len(fields) == 0 {
			continue
		}
		body, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		bodies = append(bodies, body)
	}
	return bodies, nil
}

func updateFields(plan, state WorkspaceModel) (map[string]json.RawMessage, error) {
	body, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}
