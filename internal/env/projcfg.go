package env

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/emailable/emailable-cli/internal/config"
)

const (
	projectConfigDir      = ".emailable"
	projectConfigFilename = "config.json"
)

// findProjectConfig walks up from startDir looking for .emailable/config.json.
// Walking stops at stopAt only when startDir is a descendant of it, so checkouts
// outside $HOME still find a config without leaking into unrelated dirs.
// stopAt is a parameter so tests can inject a sandbox root.
func findProjectConfig(startDir, stopAt string) (string, bool) {
	startDir = filepath.Clean(startDir)
	stopAt = filepath.Clean(stopAt)

	stopInclusive := isDescendantOrEqual(startDir, stopAt)

	dir := startDir
	for {
		candidate := filepath.Join(dir, projectConfigDir, projectConfigFilename)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}

		if stopInclusive && dir == stopAt {
			return "", false
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func isDescendantOrEqual(child, parent string) bool {
	if child == parent {
		return true
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	if rel == ".." || len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator) {
		return false
	}
	return true
}

// loadProjectConfig only accepts backend URLs on emailable.com, because the file
// comes from whatever checkout the user is in and the CLI sends the user's API key
// or OAuth tokens to these URLs. Other hosts must be set in env vars or the global
// config.
func loadProjectConfig(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}

	if (cfg.APIURL == "") != (cfg.OAuthURL == "") {
		return nil, fmt.Errorf("api_url and oauth_url must both be set")
	}

	for _, f := range []struct{ name, value string }{
		{"api_url", cfg.APIURL},
		{"oauth_url", cfg.OAuthURL},
	} {
		if f.value != "" && !isEmailableURL(f.value) {
			return nil, fmt.Errorf("%s must be an https://*.emailable.com URL in a project config; set other hosts with env vars or the global config", f.name)
		}
	}

	return cfg, nil
}

func isEmailableURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "emailable.com" || strings.HasSuffix(host, ".emailable.com")
}

// ProjectConfigPath returns the nearest project config path found by walking up from the current directory.
func ProjectConfigPath() (string, bool) {
	return findProjectConfigFromCWD()
}

func findProjectConfigFromCWD() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = string(filepath.Separator)
	}
	return findProjectConfig(cwd, home)
}
