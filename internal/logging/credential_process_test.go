// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials/processcreds"
)

// fakeKeys is what a credential_process prints, less the braces.
const fakeKeys = `"AccessKeyId":"AKIAFAKE","SecretAccessKey":"fake-secret-access-key","SessionToken":"fake-session-token"`

// processError runs command as the AWS SDK runs a credential_process, and wraps
// the error as the SDK's callers do.
func processError(t *testing.T, command string) error {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the commands are for sh")
	}
	_, err := processcreds.NewProvider(command).Retrieve(context.Background())
	if err == nil {
		t.Fatalf("%s gave credentials", command)
	}
	return fmt.Errorf("get credentials: %w", err)
}

// showsKeys reports whether detail holds a fake key. A long line is broken to
// fit, so a key can be in two pieces.
func showsKeys(detail string) bool {
	return strings.Contains(strings.Join(strings.Fields(detail), ""), "fake-")
}

func TestErrorDetailHidesWhatACredentialProcessPrinted(t *testing.T) {
	for name, tc := range map[string]struct{ printed, reason string }{
		"text after the JSON":   {`{"Version":1,` + fakeKeys + `} done`, "(invalid character 'd' after top-level value)"},
		"a field's type":        {`{"Version":"1",` + fakeKeys + `}`, "(Version has the wrong type)"},
		"a date that is none":   {`{"Version":1,` + fakeKeys + `,"Expiration":"fake-date"}`, "expects."},
		"a comma too many":      {"{\n" + fakeKeys + ",\n}", "(invalid character '}' looking for beginning of object key string)"},
		"the SDK's own words":   {`{` + fakeKeys + `, error: fake-tail`, "(invalid character 'e' looking for beginning of object key string)"},
		"no JSON":               {`export AWS_SECRET_ACCESS_KEY=fake-secret-access-key`, "(invalid character 'e' looking for beginning of value)"},
		"nothing":               {``, "(unexpected end of JSON input)"},
		"JSON, but no object":   {`"fake-secret-access-key"`, "expects."},
		"a URL with a password": {`https://user:fake-password@example.com`, "(invalid character 'h' looking for beginning of value)"},
	} {
		t.Run(name, func(t *testing.T) {
			got := flat(ErrorDetail(processError(t, "printf '%s' '"+tc.printed+"'"), nil))

			if showsKeys(got) {
				t.Errorf("the detail shows what the process printed: %s", got)
			}
			want := "get credentials: the credential_process of your AWS profile did not print the JSON that AWS expects"
			if !strings.HasPrefix(got, want) || !strings.Contains(got, tc.reason) || !strings.Contains(got, "is hidden") {
				t.Errorf("detail = %s", got)
			}
		})
	}
}

// These messages say what to fix, and hold nothing that the process printed.
func TestErrorDetailKeepsTheOtherCredentialProcessErrors(t *testing.T) {
	for want, command := range map[string]string{
		"error in credential_process: exit status 3": `echo '{` + fakeKeys + `}' && exit 3`,
		"wrong version in process output (not 1)":    `echo '{"Version":2,` + fakeKeys + `}'`,
		"missing AccessKeyId in process output":      `echo '{"Version":1,"SecretAccessKey":"fake-secret-access-key"}'`,
		"missing SecretAccessKey in process output":  `echo '{"Version":1,"AccessKeyId":"AKIAFAKE","SessionToken":"fake-session-token"}'`,
	} {
		got := flat(ErrorDetail(processError(t, command), nil))
		if got != "get credentials: process provider error: "+want {
			t.Errorf("%s: detail = %s", command, got)
		}
	}
}

// A process that never ran, or was stopped, printed nothing that the error could hold.
func TestErrorDetailSaysWhyACredentialProcessDidNotFinish(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are for sh")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	short := func(o *processcreds.Options) { o.Timeout = 100 * time.Millisecond }
	for want, retrieve := range map[string]func(t *testing.T) error{
		"error in credential_process: exit status 127": func(*testing.T) error {
			_, err := processcreds.NewProvider("/nonexistent/helper 2>/dev/null").Retrieve(context.Background())
			return err
		},
		"credential process timed out: signal: killed": func(*testing.T) error {
			_, err := processcreds.NewProvider("printf fake-secret-access-key && exec sleep 5", short).Retrieve(context.Background())
			return err
		},
		"credential process timed out: context canceled": func(*testing.T) error {
			_, err := processcreds.NewProvider("echo fake-secret-access-key").Retrieve(cancelled)
			return err
		},
		`error in credential_process: exec: "sh": executable file not found in $PATH`: func(t *testing.T) error {
			t.Setenv("PATH", t.TempDir())
			_, err := processcreds.NewProvider("echo fake-secret-access-key").Retrieve(context.Background())
			return err
		},
		"error in credential_process: fork/exec /bin/sh: resource temporarily unavailable": func(*testing.T) error {
			return &processcreds.ProviderError{Err: fmt.Errorf("error in credential_process: %w", &fs.PathError{Op: "fork/exec", Path: "/bin/sh", Err: syscall.EAGAIN})}
		},
	} {
		t.Run(want, func(t *testing.T) {
			got := flat(ErrorDetail(fmt.Errorf("get credentials: %w", retrieve(t)), nil))
			if got != "get credentials: process provider error: "+want {
				t.Errorf("detail = %s", got)
			}
		})
	}
}

func TestErrorDetailHidesWhatACredentialProcessPrintedInAnErrorThatIsOnlyText(t *testing.T) {
	err := errors.New(processError(t, `echo '{`+fakeKeys+`} x'`).Error())
	got := flat(ErrorDetail(err, nil))
	if showsKeys(got) || !strings.HasSuffix(got, "parse failed of process output: [REDACTED]") {
		t.Errorf("detail = %s", got)
	}
}
