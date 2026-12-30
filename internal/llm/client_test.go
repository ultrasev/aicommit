package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ultrasev/aicommit/internal/config"
)

func TestOpenAIClientGenerate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("unexpected auth header %q", got)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"hello"}}]}`)
	}))
	defer srv.Close()

	c, err := New(config.Settings{
		Provider: config.ProviderOpenAI, BaseURL: srv.URL + "/v1", APIKey: "secret", Model: "m",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Generate(context.Background(), "sys", "user")
	if err != nil || got != "hello" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestGeminiClientGenerate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "models/gemini-2.5-flash:generateContent") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "g-key" {
			t.Errorf("missing gemini key header")
		}
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"{\"c1\":\"feat: ok\"}"}]}}]}`)
	}))
	defer srv.Close()

	c, err := New(config.Settings{
		Provider: config.ProviderGemini, BaseURL: srv.URL, APIKey: "g-key", Model: "gemini-2.5-flash",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Generate(context.Background(), "sys", "user")
	if err != nil || !strings.Contains(got, "feat: ok") {
		t.Fatalf("got %q err=%v", got, err)
	}
}
