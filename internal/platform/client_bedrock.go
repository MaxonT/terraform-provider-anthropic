// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/bedrock"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	envBedrockAPIKey      = "AWS_BEARER_TOKEN_BEDROCK"
	defaultBedrockProject = "default"
)

// HasBedrockKey reports whether the environment holds an Amazon Bedrock API key.
// It would go in place of the AWS credentials, and Claude Managed Agents doesn't
// accept one, so every request would fail.
func (s Settings) HasBedrockKey() bool {
	return s.Platform == Bedrock && os.Getenv(envBedrockAPIKey) != ""
}

func (s Settings) bedrockOptions(ctx context.Context, extra []option.RequestOption) ([]option.RequestOption, error) {
	cfg, err := s.loadAWSConfig(ctx)
	if err != nil {
		return nil, err
	}
	opts := extra[:len(extra):len(extra)]
	if s.WorkspaceID != "" {
		opts = append(opts, option.WithHeader(workspaceHeader, s.WorkspaceID))
	}
	return append(opts, bedrock.WithConfig(cfg)), nil
}

// bedrockAnswers asks Amazon Bedrock for one cheap list. Where Claude Managed
// Agents isn't available, or the project doesn't exist, every request answers
// 404, this one too. A region can have agents and not memory stores, so the list
// is of what typeName belongs to. For a memory that is the stores: a list of its
// store's memories answers 404 once the store is gone. A 403 passes: an IAM policy
// can allow the resources of a configuration and not this list.
func bedrockAnswers(ctx context.Context, client *anthropic.Client, typeName string) error {
	var err error
	if strings.HasPrefix(typeName, bedrockTypePrefix+"memory") {
		_, err = client.Beta.Bedrock.MemoryStores.List(ctx, anthropic.BetaBedrockMemoryStoreListParams{Limit: anthropic.Int(1)})
	} else {
		_, err = client.Beta.Bedrock.Agents.List(ctx, anthropic.BetaBedrockAgentListParams{Limit: anthropic.Int(1)})
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden {
		return nil
	}
	return err
}
