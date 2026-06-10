package providers

import (
	"context"
	"fmt"
	"sort"
)

type Provider interface {
	Name() string
	DefaultModel() string
	Capabilities() ProviderCapabilities
	Stream(ctx context.Context, req CompletionRequest) (<-chan ProviderEvent, error)
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
}

type ProviderCapabilities struct {
	Streaming   bool
	NativeTools bool
	JSONMode    bool
	Vision      bool
	LongContext bool
	Local       bool
	ExternalCLI bool
	SupportsMCP bool
}

type CompletionRequest struct {
	Prompt string
}

type CompletionResponse struct {
	Output string
	Model  string
}

type ProviderEvent struct {
	Type    string
	Content string
	Error   error
}

type Router struct {
	providers map[string]Provider
}

func NewRouter() *Router {
	return &Router{providers: map[string]Provider{}}
}

func (r *Router) Register(provider Provider) {
	r.providers[provider.Name()] = provider
}

func (r *Router) Get(name string) (Provider, error) {
	provider, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %q not registered", name)
	}
	return provider, nil
}

func (r *Router) List() []Provider {
	out := make([]Provider, 0, len(r.providers))
	for _, provider := range r.providers {
		out = append(out, provider)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name() < out[j].Name()
	})
	return out
}
