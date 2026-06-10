package mock

import (
	"context"
	"fmt"
	"strings"

	"github.com/lazymarcus005/marcus-code/internal/providers"
)

type Provider struct{}

func New() *Provider {
	return &Provider{}
}

func (p *Provider) Name() string {
	return "mock"
}

func (p *Provider) DefaultModel() string {
	return "mock-v1"
}

func (p *Provider) Capabilities() providers.ProviderCapabilities {
	return providers.ProviderCapabilities{Streaming: false, JSONMode: true, Local: true}
}

func (p *Provider) Stream(ctx context.Context, req providers.CompletionRequest) (<-chan providers.ProviderEvent, error) {
	ch := make(chan providers.ProviderEvent, 1)
	go func() {
		defer close(ch)
		resp, err := p.Complete(ctx, req)
		if err != nil {
			ch <- providers.ProviderEvent{Type: "error", Error: err}
			return
		}
		ch <- providers.ProviderEvent{Type: "message", Content: resp.Output}
	}()
	return ch, nil
}

func (p *Provider) Complete(_ context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}
	switch {
	case strings.EqualFold(prompt, "say ok"):
		return &providers.CompletionResponse{Output: "ok", Model: p.DefaultModel()}, nil
	case strings.Contains(strings.ToLower(prompt), "hello"):
		return &providers.CompletionResponse{Output: "hello from Marcus mock", Model: p.DefaultModel()}, nil
	default:
		return &providers.CompletionResponse{
			Output: fmt.Sprintf("mock response: %s", prompt),
			Model:  p.DefaultModel(),
		}, nil
	}
}
