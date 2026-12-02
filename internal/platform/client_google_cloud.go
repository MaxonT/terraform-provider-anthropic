// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"fmt"
	"regexp"

	"github.com/anthropics/anthropic-sdk-go/v2/googlecloud"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"golang.org/x/oauth2"
)

var (
	// The SDK builds these values into the gateway's URL, so they have to be
	// names and nothing that could change the host.
	googleCloudProjectPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9.:-]*[a-z0-9]$`)
	googleCloudLocationPattern = regexp.MustCompile(`^[a-z0-9-]+$`)
)

func (s Settings) checkGoogleCloud() (string, error) {
	if !googleCloudProjectPattern.MatchString(s.GoogleCloudProject) {
		return "google_cloud_project", fmt.Errorf("google_cloud_project = %q is not a Google Cloud project id", s.GoogleCloudProject)
	}
	if s.GoogleCloudLocation != "" && !googleCloudLocationPattern.MatchString(s.GoogleCloudLocation) {
		return "google_cloud_location", fmt.Errorf("google_cloud_location = %q is not a Google Cloud location", s.GoogleCloudLocation)
	}
	return "", nil
}

func (s Settings) googleCloudOptions(ctx context.Context, extra []option.RequestOption) ([]option.RequestOption, error) {
	cfg := googlecloud.ClientConfig{
		Project:     s.GoogleCloudProject,
		Location:    s.googleLocation(),
		WorkspaceID: s.WorkspaceID,
	}
	if s.AuthToken != "" {
		cfg.TokenSource = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: s.AuthToken})
	}
	client, err := googlecloud.NewClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return append(client.Options[:len(client.Options):len(client.Options)], extra...), nil
}

// googleLocation is explicit so that the SDK's environment fallback never moves
// a block that left google_cloud_location unset.
func (s Settings) googleLocation() string {
	if s.GoogleCloudLocation != "" {
		return s.GoogleCloudLocation
	}
	return "global"
}
