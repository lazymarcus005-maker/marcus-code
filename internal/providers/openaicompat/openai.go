package openaicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/lazymarcus005/marcus-code/internal/config"
	"github.com/lazymarcus005/marcus-code/internal/providers"
)

type Provider struct {
	cfg    config.NamedProviderConfig
	client *http.Client
}

func New(appCfg *config.Config) *Provider {
	cfg, _ := appCfg.ProviderConfig("openai")
	return &Provider{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (p *Provider) Name() string { return "openai" }
func (p *Provider) DefaultModel() string {
	if p.cfg.Model == "" {
		return "gpt-4.1-mini"
	}
	return p.cfg.Model
}
func (p *Provider) Capabilities() providers.ProviderCapabilities {
	return providers.ProviderCapabilities{Streaming: false, NativeTools: true, JSONMode: true, LongContext: true}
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

func (p *Provider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	key := os.Getenv(p.cfg.APIKeyEnv)
	if key == "" {
		return nil, fmt.Errorf("missing api key env %s", p.cfg.APIKeyEnv)
	}

	body := map[string]any{
		"model": p.DefaultModel(),
		"messages": []map[string]string{
			{"role": "user", "content": req.Prompt},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	url := strings.TrimRight(p.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+key)
	httpReq.Header.Set("Content-Type", "application/json")

	res, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("openai-compatible request failed: %s", res.Status)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("openai-compatible response contained no choices")
	}
	return &providers.CompletionResponse{
		Output: parsed.Choices[0].Message.Content,
		Model:  p.DefaultModel(),
	}, nil
}
