package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("OPENAI_API_KEY", "from-shell")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENAI_MODEL", "")

	dir := filepath.Join(tmp, "aicommit")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, ".env"), []byte("OPENAI_BASE_URL=https://file.example/v1\nOPENAI_MODEL=file-model\n"), 0o600)

	s, err := Load(Overrides{Model: "from-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if s.BaseURL != "https://file.example/v1" || s.Model != "from-flag" || s.APIKey != "from-shell" {
		t.Fatalf("unexpected settings: %+v", s)
	}
}

func TestWriteEnv(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	p, err := WriteEnv(Settings{BaseURL: "https://api.openai.com/v1", Model: "gpt-4o-mini", APIKey: "sk-test123"})
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("bad permissions: %v %v", fi, err)
	}
}
