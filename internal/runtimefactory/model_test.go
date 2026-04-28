package runtimefactory

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	agentsdkmodel "github.com/cexll/agentsdk-go/pkg/model"
	"github.com/stellarlinkco/myclaw/internal/config"
)

func TestBuildModel_SelectsOpenAIChatCompletions(t *testing.T) {
	cfg := &config.Config{
		Agent: config.AgentConfig{
			Model:     "gpt-4o",
			MaxTokens: 4096,
		},
		Provider: config.ProviderConfig{
			Type:    "openai",
			APIKey:  "sk-test",
			BaseURL: "https://example.com/v1",
		},
	}

	mdl, err := BuildModel(cfg)
	if err != nil {
		t.Fatalf("BuildModel error: %v", err)
	}

	if got := reflect.TypeOf(mdl).String(); !strings.Contains(got, "openaiModel") {
		t.Fatalf("expected chat completions model, got %s", got)
	}
}

func TestBuildModel_SelectsOpenAIResponses(t *testing.T) {
	cfg := &config.Config{
		Agent: config.AgentConfig{
			Model:     "gpt-5.4",
			MaxTokens: 4096,
		},
		Provider: config.ProviderConfig{
			Type:         "openai",
			APIKey:       "sk-test",
			BaseURL:      "https://example.com/v1",
			UseResponses: true,
		},
	}

	mdl, err := BuildModel(cfg)
	if err != nil {
		t.Fatalf("BuildModel error: %v", err)
	}

	if got := reflect.TypeOf(mdl).String(); !strings.Contains(got, "completeToStreamAdapter") {
		t.Fatalf("expected responses adapter, got %s", got)
	}
}

func TestBuildModel_SelectsAnthropicByDefault(t *testing.T) {
	cfg := &config.Config{
		Agent: config.AgentConfig{
			Model:     "claude-sonnet-4-5-20250929",
			MaxTokens: 4096,
		},
		Provider: config.ProviderConfig{
			APIKey:  "sk-ant-test",
			BaseURL: "https://example.com/anthropic",
		},
	}

	mdl, err := BuildModel(cfg)
	if err != nil {
		t.Fatalf("BuildModel error: %v", err)
	}

	if got := reflect.TypeOf(mdl).String(); !strings.Contains(got, "anthropicModel") {
		t.Fatalf("expected anthropic model, got %s", got)
	}
}

type stubModel struct {
	resp          *agentsdkmodel.Response
	err           error
	completeCalls int
}

func (s *stubModel) Complete(context.Context, agentsdkmodel.Request) (*agentsdkmodel.Response, error) {
	s.completeCalls++
	return s.resp, s.err
}

func (s *stubModel) CompleteStream(context.Context, agentsdkmodel.Request, agentsdkmodel.StreamHandler) error {
	return errors.New("CompleteStream should not be called")
}

func TestCompleteToStreamAdapter_UsesCompleteForStream(t *testing.T) {
	inner := &stubModel{
		resp: &agentsdkmodel.Response{
			Message: agentsdkmodel.Message{
				Role:    "assistant",
				Content: "hello from complete",
			},
		},
	}
	adapter := &completeToStreamAdapter{inner: inner}

	var final *agentsdkmodel.Response
	err := adapter.CompleteStream(context.Background(), agentsdkmodel.Request{}, func(sr agentsdkmodel.StreamResult) error {
		if sr.Final {
			final = sr.Response
		}
		return nil
	})
	if err != nil {
		t.Fatalf("CompleteStream error: %v", err)
	}
	if inner.completeCalls != 1 {
		t.Fatalf("expected Complete to be called once, got %d", inner.completeCalls)
	}
	if final == nil || final.Message.Content != "hello from complete" {
		t.Fatalf("unexpected final response: %+v", final)
	}
}
