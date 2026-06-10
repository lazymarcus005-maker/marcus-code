package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/lazymarcus005/marcus-code/internal/config"
	"github.com/lazymarcus005/marcus-code/internal/orchestrator"
	"github.com/lazymarcus005/marcus-code/internal/providers"
	"github.com/lazymarcus005/marcus-code/internal/providers/anthropic"
	"github.com/lazymarcus005/marcus-code/internal/providers/mock"
	"github.com/lazymarcus005/marcus-code/internal/providers/ollama"
	"github.com/lazymarcus005/marcus-code/internal/providers/openaicompat"
	"github.com/lazymarcus005/marcus-code/internal/trace"
)

type App struct {
	Config *config.Config
	Trace  *trace.Store
	Router *providers.Router
}

func New(cfg *config.Config) (*App, error) {
	store, err := trace.NewStore(cfg.DatabasePath())
	if err != nil {
		return nil, err
	}

	router := providers.NewRouter()
	router.Register(mock.New())
	router.Register(openaicompat.New(cfg))
	router.Register(ollama.New(cfg))
	router.Register(anthropic.New(cfg))

	return &App{
		Config: cfg,
		Trace:  store,
		Router: router,
	}, nil
}

func (a *App) Close() error {
	if a == nil || a.Trace == nil {
		return nil
	}
	return a.Trace.Close()
}

func (a *App) RunPrompt(ctx context.Context, prompt, providerName string) (string, string, error) {
	sessionID, err := a.Trace.CreateSession(providerName, prompt)
	if err != nil {
		return "", "", err
	}

	provider, err := a.Router.Get(providerName)
	if err != nil {
		return sessionID, "", err
	}

	a.Trace.AppendEvent(sessionID, trace.Event{
		Type:          "model_call",
		Provider:      provider.Name(),
		Model:         provider.DefaultModel(),
		ResultSummary: "request submitted",
	})

	orch := orchestrator.New(a.Trace)
	resp, err := orch.Run(ctx, orchestrator.Request{
		SessionID: sessionID,
		Provider:  provider,
		Prompt:    prompt,
	})
	if err != nil {
		a.Trace.AppendEvent(sessionID, trace.Event{
			Type:  "error",
			Error: err.Error(),
		})
		return sessionID, "", err
	}

	a.Trace.AppendEvent(sessionID, trace.Event{
		Type:          "final",
		Provider:      provider.Name(),
		Model:         provider.DefaultModel(),
		ResultSummary: resp.Output,
	})

	return sessionID, resp.Output, nil
}

func (a *App) Doctor() []string {
	var checks []string
	checks = append(checks, fmt.Sprintf("config path: %s", a.Config.ConfigPath))
	checks = append(checks, fmt.Sprintf("project dir: %s", a.Config.ProjectRoot))
	checks = append(checks, fmt.Sprintf("database: %s", a.Config.DatabasePath()))
	for _, p := range a.Router.List() {
		caps := p.Capabilities()
		checks = append(checks, fmt.Sprintf("provider=%s streaming=%t local=%t external_cli=%t", p.Name(), caps.Streaming, caps.Local, caps.ExternalCLI))
	}
	return checks
}

func DetectPrompt(argPrompt string) (string, error) {
	if strings.TrimSpace(argPrompt) != "" {
		return argPrompt, nil
	}

	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return "", errors.New("no prompt provided")
	}

	data, err := os.ReadFile(os.Stdin.Name())
	if err == nil && len(data) > 0 {
		return strings.TrimSpace(string(data)), nil
	}

	raw, err := ioReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func ioReadAll(file *os.File) ([]byte, error) {
	var builder strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := file.Read(buf)
		if n > 0 {
			builder.Write(buf[:n])
		}
		if err != nil {
			if errors.Is(err, os.ErrClosed) {
				break
			}
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}
	}
	return []byte(builder.String()), nil
}
