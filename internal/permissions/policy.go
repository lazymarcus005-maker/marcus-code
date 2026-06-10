package permissions

import (
	"path/filepath"
	"strings"

	"github.com/lazymarcus005/marcus-code/internal/config"
)

type Decision string

const (
	Allow Decision = "allow"
	Ask   Decision = "ask"
	Deny  Decision = "deny"
)

type Policy struct {
	cfg config.PermissionConfig
}

func New(cfg config.PermissionConfig) *Policy {
	return &Policy{cfg: cfg}
}

func (p *Policy) EvaluateRead(path string) Decision {
	clean := filepath.ToSlash(path)
	for _, pattern := range p.cfg.DenyReadPaths {
		if matchPattern(pattern, clean) {
			return Deny
		}
	}
	return Allow
}

func (p *Policy) EvaluateShell(command string) Decision {
	normalized := strings.ToLower(strings.TrimSpace(command))
	for _, denied := range p.cfg.DenyCommands {
		if wildcardMatch(strings.ToLower(denied), normalized) {
			return Deny
		}
	}
	if p.cfg.DefaultShellPolicy == "allow" {
		return Allow
	}
	return Ask
}

func matchPattern(pattern, candidate string) bool {
	ok, err := filepath.Match(filepath.ToSlash(pattern), candidate)
	if err == nil && ok {
		return true
	}
	return strings.EqualFold(filepath.ToSlash(pattern), candidate)
}

func wildcardMatch(pattern, candidate string) bool {
	pattern = strings.ReplaceAll(pattern, "*", ".*")
	matched, _ := filepath.Match(strings.ReplaceAll(pattern, ".*", "*"), candidate)
	if matched {
		return true
	}
	return strings.Contains(candidate, strings.Trim(strings.ReplaceAll(pattern, ".*", ""), " "))
}
