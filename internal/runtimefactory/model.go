package runtimefactory

import (
	"context"
	"errors"
	"strings"

	agentsdkmodel "github.com/cexll/agentsdk-go/pkg/model"
	"github.com/stellarlinkco/myclaw/internal/config"
)

// BuildModel creates the concrete agentsdk-go model implementation for the
// configured provider. OpenAI can optionally use the Responses API.
func BuildModel(cfg *config.Config) (agentsdkmodel.Model, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}

	switch strings.ToLower(strings.TrimSpace(cfg.Provider.Type)) {
	case "openai":
		openAICfg := agentsdkmodel.OpenAIConfig{
			APIKey:    cfg.Provider.APIKey,
			BaseURL:   cfg.Provider.BaseURL,
			Model:     cfg.Agent.Model,
			MaxTokens: cfg.Agent.MaxTokens,
		}
		if cfg.Provider.UseResponses {
			mdl, err := agentsdkmodel.NewOpenAIResponses(openAICfg)
			if err != nil {
				return nil, err
			}
			return &completeToStreamAdapter{inner: mdl}, nil
		}
		return agentsdkmodel.NewOpenAI(openAICfg)
	default:
		return agentsdkmodel.NewAnthropic(agentsdkmodel.AnthropicConfig{
			APIKey:    cfg.Provider.APIKey,
			BaseURL:   cfg.Provider.BaseURL,
			Model:     cfg.Agent.Model,
			MaxTokens: cfg.Agent.MaxTokens,
		})
	}
}

// completeToStreamAdapter routes CompleteStream through Complete. This makes
// Responses API integration tolerant of OpenAI-compatible gateways that support
// final /responses payloads but emit incomplete streaming events.
type completeToStreamAdapter struct {
	inner agentsdkmodel.Model
}

func (a *completeToStreamAdapter) Complete(ctx context.Context, req agentsdkmodel.Request) (*agentsdkmodel.Response, error) {
	if a == nil || a.inner == nil {
		return nil, errors.New("wrapped model is nil")
	}
	return a.inner.Complete(ctx, req)
}

func (a *completeToStreamAdapter) CompleteStream(
	ctx context.Context,
	req agentsdkmodel.Request,
	cb agentsdkmodel.StreamHandler,
) error {
	if cb == nil {
		return errors.New("stream callback required")
	}

	resp, err := a.Complete(ctx, req)
	if err != nil {
		return err
	}

	return cb(agentsdkmodel.StreamResult{
		Final:    true,
		Response: resp,
	})
}
