package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPrecedenceAndXDG(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("GEMINI_API_KEY", "shell-key")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AICOMMIT_PROVIDER", "")
	t.Setenv("AICOMMIT_MODEL", "")

	dir := filepath.Join(tmp, "aicommit")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "config.toml"), []byte("provider = \"openai\"\nmodel = \"from-file\"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".env"), []byte("OPENAI_API_KEY=from-dotenv\n"), 0o600)

	s, err := Load(FileConfig{Model: "from-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Provider != "openai" || s.Model != "from-flag" || s.APIKey != "from-dotenv" {
		t.Fatalf("unexpected settings: %+v", s)
	}

	// Shell environment beats dotenv.
	t.Setenv("OPENAI_API_KEY", "shell-openai")
	s, err = Load(FileConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if s.APIKey != "shell-openai" {
		t.Fatalf("expected shell env to win, got %s", s.APIKey)
	}
}

func TestWriteEnvKey(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	p, err := WriteEnvKey("GEMINI_API_KEY", "abc123456")
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("bad permissions: %v %v", fi, err)
	}
	if _, err := WriteEnvKey("OPENAI_API_KEY", "sk-test"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	if !strings.Contains(string(data), "GEMINI_API_KEY=abc123456") || !strings.Contains(string(data), "OPENAI_API_KEY=sk-test") {
		t.Fatalf("unexpected env file: %s", data)
	}
}
