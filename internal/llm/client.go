// Package llm provides chat completion clients for Gemini, OpenAI-compatible,
// and Anthropic APIs.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ultrasev/aicommit/internal/config"
)

// Client generates a completion from a system and user prompt.
type Client interface {
	Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// New builds a client for the configured provider protocol.
func New(s config.Settings) (Client, error) {
	if s.APIKey == "" && !isLocalEndpoint(s.BaseURL) {
		return nil, fmt.Errorf("no API key found for provider %q; set the provider's env var or run `aicommit config init`", s.Provider)
	}
	httpClient := &http.Client{Timeout: 60 * time.Second}
	switch s.Provider {
	case config.ProviderGemini:
		return &geminiClient{baseURL: s.BaseURL, model: s.Model, apiKey: s.APIKey, http: httpClient}, nil
	case config.ProviderAnthropic:
		return &anthropicClient{baseURL: s.BaseURL, model: s.Model, apiKey: s.APIKey, http: httpClient}, nil
	case config.ProviderOpenAI, "":
		return &openAIClient{baseURL: s.BaseURL, model: s.Model, apiKey: s.APIKey, http: httpClient}, nil
	default:
		// Any custom provider name with a base_url is treated as OpenAI-compatible.
		if s.BaseURL != "" {
			return &openAIClient{baseURL: s.BaseURL, model: s.Model, apiKey: s.APIKey, http: httpClient}, nil
		}
		return nil, fmt.Errorf("unsupported provider %q (use gemini, openai, anthropic, or set base_url)", s.Provider)
	}
}

func isLocalEndpoint(baseURL string) bool {
	return strings.HasPrefix(baseURL, "http://localhost") || strings.HasPrefix(baseURL, "http://127.0.0.1")
}

func doJSON(ctx context.Context, hc *http.Client, url string, headers map[string]string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(data), 400))
	}
	return data, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// --- OpenAI-compatible (/chat/completions) ---

type openAIClient struct {
	baseURL, model, apiKey string
	http                   *http.Client
}

func (c *openAIClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	headers := map[string]string{}
	if c.apiKey != "" {
		headers["Authorization"] = "Bearer " + c.apiKey
	}
	payload := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0.5,
	}
	data, err := doJSON(ctx, c.http, c.baseURL+"/chat/completions", headers, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", errors.New("empty completion returned by model")
	}
	return out.Choices[0].Message.Content, nil
}

// --- Google Gemini (native generateContent) ---

type geminiClient struct {
	baseURL, model, apiKey string
	http                   *http.Client
}

func (c *geminiClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	url := fmt.Sprintf("%s/models/%s:generateContent", c.baseURL, c.model)
	headers := map[string]string{"x-goog-api-key": c.apiKey}
	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{{
			"role":  "user",
			"parts": []map[string]string{{"text": userPrompt}},
		}},
		"generationConfig": map[string]any{
			"temperature":      0.5,
			"responseMimeType": "application/json",
		},
	}
	data, err := doJSON(ctx, c.http, url, headers, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	var sb strings.Builder
	if len(out.Candidates) > 0 {
		for _, p := range out.Candidates[0].Content.Parts {
			sb.WriteString(p.Text)
		}
	}
	if strings.TrimSpace(sb.String()) == "" {
		return "", errors.New("empty completion returned by Gemini")
	}
	return sb.String(), nil
}

// --- Anthropic (/messages) ---

type anthropicClient struct {
	baseURL, model, apiKey string
	http                   *http.Client
}

func (c *anthropicClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	headers := map[string]string{
		"x-api-key":         c.apiKey,
		"anthropic-version": "2023-06-01",
	}
	payload := map[string]any{
		"model":      c.model,
		"max_tokens": 1024,
		"system":     systemPrompt,
		"messages":   []map[string]string{{"role": "user", "content": userPrompt}},
	}
	data, err := doJSON(ctx, c.http, c.baseURL+"/messages", headers, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	var sb strings.Builder
	for _, b := range out.Content {
		sb.WriteString(b.Text)
	}
	if strings.TrimSpace(sb.String()) == "" {
		return "", errors.New("empty completion returned by Anthropic")
	}
	return sb.String(), nil
}
