package orchestrator

import (
	"context"
	"strings"

	"github.com/lazymarcus005/marcus-code/internal/providers"
	"github.com/lazymarcus005/marcus-code/internal/trace"
)

type Request struct {
	SessionID string
	Provider  providers.Provider
	Prompt    string
}

type Response struct {
	Output string
}

type Orchestrator struct {
	trace *trace.Store
}

func New(store *trace.Store) *Orchestrator {
	return &Orchestrator{trace: store}
}

func (o *Orchestrator) Run(ctx context.Context, req Request) (*Response, error) {
	resp, err := req.Provider.Complete(ctx, providers.CompletionRequest{
		Prompt: req.Prompt,
	})
	if err != nil {
		return nil, err
	}

	o.trace.AppendEvent(req.SessionID, trace.Event{
		Type:          "observation",
		Provider:      req.Provider.Name(),
		Model:         req.Provider.DefaultModel(),
		ResultSummary: strings.TrimSpace(resp.Output),
	})

	return &Response{Output: resp.Output}, nil
}
