// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os/exec"
	"strings"

	"github.com/aws/aws-sdk-go-v2/credentials/processcreds"
)

// credentialProcessDetail renders the failure of an AWS profile's
// credential_process without what the process printed. The AWS SDK quotes all of
// that when it cannot read it, and the keys are in it. The SDK's own words stay
// only where they cannot hold the output: a fixed message, how the process ended,
// or why it never ran. ok is false for those, and for every other error.
func credentialProcessDetail(err error) (detail string, ok bool) {
	var process *processcreds.ProviderError
	if !errors.As(err, &process) {
		return "", false
	}
	cause := errors.Unwrap(process.Err)
	var exit *exec.ExitError
	var noShell *exec.Error
	var notStarted *fs.PathError
	if cause == nil || errors.As(cause, &exit) || errors.As(cause, &noShell) || errors.As(cause, &notStarted) ||
		errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "", false
	}
	// What wraps the error says what the credentials were for.
	purpose, wrapped := strings.CutSuffix(err.Error(), process.Error())
	if !wrapped {
		purpose = ""
	}
	// Neither reason holds more of the output than one character.
	reason := ""
	var syntax *json.SyntaxError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(cause, &syntax):
		reason = " (" + syntax.Error() + ")"
	case errors.As(cause, &wrongType) && wrongType.Field != "":
		reason = " (" + wrongType.Field + " has the wrong type)"
	}
	return purpose + "the credential_process of your AWS profile did not print the JSON that AWS expects" + reason +
		". What it printed is hidden, because it can hold credentials. Run the command yourself to see it.", true
}
