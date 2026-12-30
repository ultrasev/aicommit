// Package config resolves OpenAI-compatible endpoint settings from
// environment variables, dotenv files, and CLI overrides.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Defaults for an OpenAI-compatible endpoint.
const (
	DefaultBaseURL = "https://api.openai.com/v1"
	DefaultModel   = "gpt-4o-mini"
)

// Overrides holds optional CLI flag values.
type Overrides struct {
	BaseURL string
	Model   string
	APIKey  string
}

// Settings is the resolved runtime configuration.
type Settings struct {
	BaseURL string
	Model   string
	APIKey  string
}

// EnvFilePath returns ~/.config/aicommit/.env (honoring XDG_CONFIG_HOME).
func EnvFilePath() (string, error) {
	var dir string
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		dir = filepath.Join(xdg, "aicommit")
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config", "aicommit")
	}
	return filepath.Join(dir, ".env"), nil
}

// Load resolves settings with precedence:
// flags > process env > ./.env > ~/.config/aicommit/.env > defaults.
func Load(overrides Overrides) (Settings, error) {
	if path, err := EnvFilePath(); err == nil {
		_ = loadDotEnv(path)
	}
	_ = loadDotEnv(".env")

	s := Settings{
		BaseURL: strings.TrimRight(firstNonEmpty(os.Getenv("OPENAI_BASE_URL"), DefaultBaseURL), "/"),
		Model:   firstNonEmpty(os.Getenv("OPENAI_MODEL"), DefaultModel),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
	}
	if overrides.BaseURL != "" {
		s.BaseURL = strings.TrimRight(strings.TrimSpace(overrides.BaseURL), "/")
	}
	if overrides.Model != "" {
		s.Model = strings.TrimSpace(overrides.Model)
	}
	if overrides.APIKey != "" {
		s.APIKey = strings.TrimSpace(overrides.APIKey)
	}
	return s, nil
}

// WriteEnv writes a complete OPENAI_* dotenv file (0600) to ~/.config/aicommit/.env.
func WriteEnv(s Settings) (string, error) {
	path, err := EnvFilePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	content := fmt.Sprintf("OPENAI_BASE_URL=%s\nOPENAI_MODEL=%s\nOPENAI_API_KEY=%s\n",
		s.BaseURL, s.Model, s.APIKey)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", err
	}
	_ = os.Chmod(path, 0o600)
	return path, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
	return sc.Err()
}

// MaskKey masks an API key for safe display.
func MaskKey(k string) string {
	if k == "" {
		return "(not set)"
	}
	if len(k) <= 8 {
		return "****"
	}
	return k[:4] + "..." + k[len(k)-4:]
}
