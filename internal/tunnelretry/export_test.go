// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tunnelretry

import (
	"context"
	"net/http"
	"time"
)

// Window is how long after a create a 404 is not believed.
const Window = window

// Grace is how long past the window the read after a create may run.
const Grace = grace

// MaxBody is the most that is read of the answer to a create.
const MaxBody = maxBody

// TransportWithClock is Transport for a test that cannot sit through a wait.
func TransportWithClock(
	base http.RoundTripper,
	now func() time.Time,
	sleep func(context.Context, time.Duration) error,
	timeout func(context.Context, time.Duration) (context.Context, context.CancelFunc),
) http.RoundTripper {
	return newTransport(base, clock{now, sleep, timeout})
}
