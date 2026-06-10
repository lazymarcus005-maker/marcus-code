package anthropic

import (
	"context"
	"fmt"

	"github.com/lazymarcus005/marcus-code/internal/config"
	"github.com/lazymarcus005/marcus-code/internal/providers"
)

type Provider struct {
	cfg config.NamedProviderConfig
}

func New(appCfg *config.Config) *Provider {
	cfg, _ := appCfg.ProviderConfig("anthropic-go")
	return &Provider{cfg: cfg}
}

func (p *Provider) Name() string { return "anthropic-go" }
func (p *Provider) DefaultModel() string {
	if p.cfg.Model == "" {
		return "claude-sonnet-latest"
	}
	return p.cfg.Model
}
func (p *Provider) Capabilities() providers.ProviderCapabilities {
	return providers.ProviderCapabilities{Streaming: true, NativeTools: true, JSONMode: true, LongContext: true}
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
func (p *Provider) Complete(_ context.Context, _ providers.CompletionRequest) (*providers.CompletionResponse, error) {
	return nil, fmt.Errorf("anthropic-go provider is scaffolded but not implemented in this MVP")
}
