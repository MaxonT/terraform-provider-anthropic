// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

// sentSecrets lists which write-only keys a request body carries.
func sentSecrets(body []byte) (secret, token string) {
	return gjson.GetBytes(body, "secret").String(), gjson.GetBytes(body, "arm.token").String()
}

type writeOnlyArm struct {
	Token        types.String `tfsdk:"token_wo" json:"token,optional,write_only"`
	TokenVersion types.Int64  `tfsdk:"token_wo_version"`
	Label        types.String `tfsdk:"label" json:"label,optional"`
}

type writeOnlyModel struct {
	ID            types.String  `tfsdk:"id" json:"id,computed"`
	Name          types.String  `tfsdk:"name" json:"name,optional"`
	Secret        types.String  `tfsdk:"secret_wo" json:"secret,required,write_only"`
	SecretVersion types.Int64   `tfsdk:"secret_wo_version"`
	Arm           *writeOnlyArm `tfsdk:"arm" json:"arm,optional"`
}

// A plan as Terraform hands it over: write-only values are null.
func plannedWriteOnly(name string, secretVersion int64, arm *writeOnlyArm) *writeOnlyModel {
	return &writeOnlyModel{
		ID:            types.StringValue("cred_1"),
		Name:          types.StringValue(name),
		Secret:        types.StringNull(),
		SecretVersion: types.Int64Value(secretVersion),
		Arm:           arm,
	}
}

func TestApplyWriteOnlyCreateSendsEverySecret(t *testing.T) {
	config := &writeOnlyModel{
		Secret: types.StringValue("s3cret"),
		Arm:    &writeOnlyArm{Token: types.StringValue("tok")},
	}
	plan := plannedWriteOnly("a", 1, &writeOnlyArm{Token: types.StringNull()})

	ApplyWriteOnly(plan, config, nil)

	got, err := Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"arm":{"token":"tok"},"name":"a","secret":"s3cret"}`
	if string(got) != want {
		t.Fatalf("create body\n got: %s\nwant: %s", got, want)
	}
}

func TestApplyWriteOnlyUpdateSendsOnlyChangedVersions(t *testing.T) {
	config := &writeOnlyModel{
		Secret: types.StringValue("new-secret"),
		Arm:    &writeOnlyArm{Token: types.StringValue("new-tok")},
	}
	state := plannedWriteOnly("a", 1, &writeOnlyArm{Token: types.StringNull(), TokenVersion: types.Int64Value(7)})

	// An unrelated edit: neither version moved, so no secret is sent.
	plan := plannedWriteOnly("b", 1, &writeOnlyArm{Token: types.StringNull(), TokenVersion: types.Int64Value(7)})
	ApplyWriteOnly(plan, config, state)
	got, err := MarshalForUpdate(plan, state)
	if err != nil {
		t.Fatal(err)
	}
	if secret, token := sentSecrets(got); secret != "" || token != "" || gjson.GetBytes(got, "name").String() != "b" {
		t.Fatalf("unrelated update sent %s", got)
	}

	// The top-level version moved: only that secret is sent.
	plan = plannedWriteOnly("a", 2, &writeOnlyArm{Token: types.StringNull(), TokenVersion: types.Int64Value(7)})
	ApplyWriteOnly(plan, config, state)
	got, err = MarshalForUpdate(plan, state)
	if err != nil {
		t.Fatal(err)
	}
	if secret, token := sentSecrets(got); secret != "new-secret" || token != "" {
		t.Fatalf("top-level version bump sent %s", got)
	}

	// The arm's version moved: only the arm's secret is sent.
	plan = plannedWriteOnly("a", 1, &writeOnlyArm{Token: types.StringNull(), TokenVersion: types.Int64Value(8)})
	ApplyWriteOnly(plan, config, state)
	got, err = MarshalForUpdate(plan, state)
	if err != nil {
		t.Fatal(err)
	}
	if secret, token := sentSecrets(got); secret != "" || token != "new-tok" {
		t.Fatalf("arm version bump sent %s", got)
	}
}

func TestApplyWriteOnlyObjectAddedByUpdate(t *testing.T) {
	config := &writeOnlyModel{
		Secret: types.StringValue("s3cret"),
		Arm:    &writeOnlyArm{Token: types.StringValue("tok")},
	}
	// The prior state has no arm, so the new arm's secret is sent without a
	// version change.
	state := plannedWriteOnly("a", 1, nil)
	plan := plannedWriteOnly("a", 1, &writeOnlyArm{Token: types.StringNull()})

	ApplyWriteOnly(plan, config, state)

	if plan.Arm.Token.ValueString() != "tok" {
		t.Fatalf("arm token not copied: %v", plan.Arm.Token)
	}
	if !plan.Secret.IsNull() {
		t.Fatalf("unchanged top-level secret was copied: %v", plan.Secret)
	}
}

func TestApplyWriteOnlyToleratesMissingConfigObject(t *testing.T) {
	config := &writeOnlyModel{Secret: types.StringValue("s3cret")}
	plan := plannedWriteOnly("a", 1, &writeOnlyArm{Token: types.StringNull()})

	ApplyWriteOnly(plan, config, nil)

	if !plan.Arm.Token.IsNull() {
		t.Fatalf("token should stay null without a configured arm: %v", plan.Arm.Token)
	}
}

type writeOnlyMapModel struct {
	Headers        customfield.Map[types.String]  `tfsdk:"headers_wo" json:"headers,optional,write_only,write_only_keys=header_names"`
	HeadersVersion types.Int64                    `tfsdk:"headers_wo_version"`
	HeaderNames    customfield.List[types.String] `tfsdk:"header_names" json:"header_names,computed"`
}

func writeOnlyHeaders(values map[string]types.String) customfield.Map[types.String] {
	return customfield.NewMapMust(context.Background(), values)
}

func TestApplyWriteOnlyMapRemovesKeys(t *testing.T) {
	ctx := context.Background()
	names, diags := customfield.NewList[types.String](ctx, []types.String{types.StringValue("Authorization"), types.StringValue("x-old")})
	if diags.HasError() {
		t.Fatal(diags)
	}
	state := &writeOnlyMapModel{
		Headers:        customfield.NullMap[types.String](ctx),
		HeadersVersion: types.Int64Value(1),
		HeaderNames:    names,
	}
	tests := []struct {
		name    string
		config  customfield.Map[types.String]
		version types.Int64
		want    string
	}{
		{
			name:    "a removed key is sent as null, and a key in another case is not",
			config:  writeOnlyHeaders(map[string]types.String{"authorization": types.StringValue("new")}),
			version: types.Int64Value(2),
			want:    `{"headers":{"authorization":"new","x-old":null}}`,
		},
		{
			name:    "a removed map clears every key",
			config:  customfield.NullMap[types.String](ctx),
			version: types.Int64Value(2),
			want:    `{"headers":{"Authorization":null,"x-old":null}}`,
		},
		{
			name:    "removing the map and its version clears every key",
			config:  customfield.NullMap[types.String](ctx),
			version: types.Int64Null(),
			want:    `{"headers":{"Authorization":null,"x-old":null}}`,
		},
		{
			name:    "an unchanged version sends nothing",
			config:  writeOnlyHeaders(map[string]types.String{"authorization": types.StringValue("new")}),
			version: types.Int64Value(1),
			want:    `{}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := &writeOnlyMapModel{
				Headers:        customfield.NullMap[types.String](ctx),
				HeadersVersion: test.version,
				HeaderNames:    names,
			}
			ApplyWriteOnly(plan, &writeOnlyMapModel{Headers: test.config}, state)

			got, err := MarshalForUpdate(plan, state)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Fatalf("update body\n got: %s\nwant: %s", got, test.want)
			}
		})
	}
}
