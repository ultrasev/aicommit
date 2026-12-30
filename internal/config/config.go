// Package config manages layered configuration under ~/.config/aicommit.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Supported provider protocols.
const (
	ProviderGemini    = "gemini"
	ProviderOpenAI    = "openai"
	ProviderAnthropic = "anthropic"
)

// DefaultBaseURLs for each built-in provider protocol.
const (
	DefaultGeminiBaseURL    = "https://generativelanguage.googleapis.com/v1beta"
	DefaultOpenAIBaseURL    = "https://api.openai.com/v1"
	DefaultAnthropicBaseURL = "https://api.anthropic.com/v1"
)

// FileConfig is the TOML schema stored in config.toml (non-secret settings).
type FileConfig struct {
	Provider string `toml:"provider"`
	Model    string `toml:"model"`
	BaseURL  string `toml:"base_url"`
}

// Settings is the fully resolved runtime configuration.
type Settings struct {
	Provider string
	Model    string
	APIKey   string
	BaseURL  string
}

// Dir returns the configuration directory (~/.config/aicommit by default,
// honoring XDG_CONFIG_HOME).
func Dir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "aicommit"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "aicommit"), nil
}

func configFilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// EnvFilePath returns ~/.config/aicommit/.env where provider API keys live.
func EnvFilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".env"), nil
}

// Load resolves settings with precedence:
// flags > process env > ./.env > ~/.config/aicommit/.env > config.toml > defaults.
func Load(overrides FileConfig) (Settings, error) {
	var s Settings

	// 1. Load dotenv files into process env (only if not already set).
	envPath, err := EnvFilePath()
	if err == nil {
		_ = loadDotEnv(envPath)
	}
	_ = loadDotEnv(".env")

	// 2. Start with config.toml values.
	var fc FileConfig
	if path, err := configFilePath(); err == nil {
		if _, err := os.Stat(path); err == nil {
			if _, err := toml.DecodeFile(path, &fc); err != nil {
				return s, fmt.Errorf("parse config %s: %w", path, err)
			}
		}
	}
	s.Provider = fc.Provider
	s.Model = fc.Model
	s.BaseURL = fc.BaseURL

	// 3. Apply environment (AICOMMIT_* overrides protocol-specific env vars).
	if s.Provider == "" {
		s.Provider = detectProviderFromEnv()
	}
	if p := os.Getenv("AICOMMIT_PROVIDER"); p != "" {
		s.Provider = p
	}
	s.Model = firstNonEmpty(os.Getenv("AICOMMIT_MODEL"), s.Model)
	s.BaseURL = firstNonEmpty(os.Getenv("AICOMMIT_BASE_URL"), s.BaseURL)

	if s.Provider == "" {
		s.Provider = ProviderGemini
	}
	s.Provider = strings.ToLower(strings.TrimSpace(s.Provider))
	s.APIKey = keyFromEnvForProvider(s.Provider)

	// 4. Explicit CLI flags win.
	applyOverrides(&s, overrides)

	if s.Model == "" {
		s.Model = defaultModel(s.Provider)
	}
	if s.BaseURL == "" {
		s.BaseURL = defaultBaseURL(s.Provider)
	}
	s.BaseURL = strings.TrimRight(s.BaseURL, "/")
	return s, nil
}

func applyOverrides(s *Settings, f FileConfig) {
	if f.Provider != "" {
		p := strings.ToLower(strings.TrimSpace(f.Provider))
		if p != s.Provider && f.Model == "" {
			s.Model = ""
		}
		if p != s.Provider && f.BaseURL == "" {
			s.BaseURL = ""
		}
		s.Provider = p
		s.APIKey = keyFromEnvForProvider(s.Provider)
	}
	if f.Model != "" {
		s.Model = f.Model
	}
	if f.BaseURL != "" {
		s.BaseURL = f.BaseURL
	}
}

func detectProviderFromEnv() string {
	switch {
	case os.Getenv("GEMINI_API_KEY") != "" || os.Getenv("GOOGLE_API_KEY") != "":
		return ProviderGemini
	case os.Getenv("OPENAI_API_KEY") != "":
		return ProviderOpenAI
	case os.Getenv("ANTHROPIC_API_KEY") != "":
		return ProviderAnthropic
	default:
		return ""
	}
}

func keyFromEnvForProvider(provider string) string {
	switch provider {
	case ProviderGemini:
		return firstNonEmpty(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY"))
	case ProviderOpenAI:
		return os.Getenv("OPENAI_API_KEY")
	case ProviderAnthropic:
		return os.Getenv("ANTHROPIC_API_KEY")
	default:
		// Custom OpenAI-compatible providers can use AICOMMIT_API_KEY.
		return os.Getenv("AICOMMIT_API_KEY")
	}
}

func defaultModel(provider string) string {
	switch provider {
	case ProviderGemini:
		return "gemini-2.5-flash"
	case ProviderAnthropic:
		return "claude-sonnet-4-5"
	default:
		return "gpt-4o-mini"
	}
}

func defaultBaseURL(provider string) string {
	switch provider {
	case ProviderGemini:
		return DefaultGeminiBaseURL
	case ProviderAnthropic:
		return DefaultAnthropicBaseURL
	default:
		return DefaultOpenAIBaseURL
	}
}

// WriteEnvKey writes or updates a KEY=VALUE line in ~/.config/aicommit/.env
// with 0600 permissions.
func WriteEnvKey(key, value string) (string, error) {
	path, err := EnvFilePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}

	lines := map[string]string{}
	var order []string
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			trim := strings.TrimSpace(line)
			if trim == "" {
				continue
			}
			if k, v, ok := strings.Cut(trim, "="); ok {
				k = strings.TrimSpace(k)
				if _, exists := lines[k]; !exists {
					order = append(order, k)
				}
				lines[k] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
	}
	if _, exists := lines[key]; !exists {
		order = append(order, key)
	}
	lines[key] = value

	var sb strings.Builder
	for _, k := range order {
		fmt.Fprintf(&sb, "%s=%s\n", k, lines[k])
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		return "", err
	}
	_ = os.Chmod(path, 0o600)
	return path, nil
}

// Save writes config.toml with non-secret settings.
func Save(fc FileConfig) (string, error) {
	path, err := configFilePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := toml.NewEncoder(f).Encode(fc); err != nil {
		return "", err
	}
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
