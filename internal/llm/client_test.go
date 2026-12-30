package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ultrasev/aicommit/internal/config"
)

func TestClientGenerate(t *testing.T) {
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

	c, err := New(config.Settings{BaseURL: srv.URL + "/v1", APIKey: "secret", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Generate(context.Background(), "sys", "user")
	if err != nil || got != "hello" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestNewRequiresKey(t *testing.T) {
	if _, err := New(config.Settings{}); err == nil {
		t.Fatal("expected error when API key is empty")
	}
}
