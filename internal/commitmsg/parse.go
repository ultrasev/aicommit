// Package commitmsg builds prompts and extracts commit message candidates
// from LLM responses.
package commitmsg

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// MaxDiffBytes caps the diff sent to the LLM to avoid oversized requests.
const MaxDiffBytes = 120_000

var fencedBlockRe = regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)\\s*```")

// LanguageName maps common shorthand codes to descriptive language names.
func LanguageName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "", "en", "english":
		return "English"
	case "zh", "cn", "zh-cn", "zh-hans", "chinese":
		return "Simplified Chinese (简体中文)"
	case "zh-tw", "zh-hant", "tw":
		return "Traditional Chinese (繁體中文)"
	case "ja", "jp":
		return "Japanese (日本語)"
	case "ko", "kr":
		return "Korean (한국어)"
	default:
		return code
	}
}

// SystemPrompt builds the system prompt for the given commit language.
func SystemPrompt(language string) string {
	return fmt.Sprintf(`You are an expert software engineer writing Git commit messages.
Return only the requested JSON object. Each commit message must follow Conventional Commits:
<type>(<optional scope>): <concise summary>
Rules:
- Keep type and scope in English lowercase (allowed types: feat, fix, docs, style, refactor, test, chore, perf, build, ci).
- Write the summary (and any body) in %s.`, LanguageName(language))
}

// BuildPrompt formats a staged diff into a prompt requesting candidate messages.
func BuildPrompt(diff, language string) string {
	truncated := false
	if len(diff) > MaxDiffBytes {
		diff = diff[:MaxDiffBytes]
		truncated = true
	}
	suffix := ""
	if truncated {
		suffix = "\n\n(Note: diff was truncated due to size.)"
	}
	return fmt.Sprintf(`Based on the following git diff, propose 5 distinct commit messages in %s (keep the Conventional Commits type/scope prefix in English).
Return strictly a JSON object in the form:
{"c1":"type(scope): message","c2":"type(scope): message","c3":"type(scope): message","c4":"type(scope): message","c5":"type(scope): message"}

git diff:
%s%s`, LanguageName(language), diff, suffix)
}

// ParseCandidates extracts commit messages from plain JSON, markdown-fenced JSON,
// or a raw JSON array/object embedded in surrounding prose.
func ParseCandidates(raw string) ([]string, error) {
	for _, candidate := range candidateJSONBlobs(raw) {
		if msgs, ok := decodeCandidates(candidate); ok && len(msgs) > 0 {
			return msgs, nil
		}
	}
	return nil, fmt.Errorf("no valid commit messages found in model response")
}

func candidateJSONBlobs(raw string) []string {
	raw = strings.TrimSpace(raw)
	blobs := []string{raw}
	for _, m := range fencedBlockRe.FindAllStringSubmatch(raw, -1) {
		blobs = append([]string{m[1]}, blobs...)
	}
	if start := strings.IndexAny(raw, "{["); start >= 0 {
		if end := strings.LastIndexAny(raw, "]}"); end > start {
			blobs = append(blobs, raw[start:end+1])
		}
	}
	return blobs
}

func decodeCandidates(s string) ([]string, bool) {
	s = strings.TrimSpace(s)
	var values []string
	switch {
	case strings.HasPrefix(s, "["):
		if err := json.Unmarshal([]byte(s), &values); err != nil {
			return nil, false
		}
	case strings.HasPrefix(s, "{"):
		var obj map[string]any
		if err := json.Unmarshal([]byte(s), &obj); err != nil {
			return nil, false
		}
		// Support {"candidates": [...]} as well as {"c1": "...", ...}.
		if arr, ok := obj["candidates"].([]any); ok {
			for _, v := range arr {
				if str, ok := v.(string); ok {
					values = append(values, str)
				}
			}
		} else {
			// Sort keys so c1..c5 preserve model priority order.
			for i := 1; i <= 50; i++ {
				key := fmt.Sprintf("c%d", i)
				if str, ok := obj[key].(string); ok {
					values = append(values, str)
				}
			}
			if len(values) == 0 {
				for _, v := range obj {
					if str, ok := v.(string); ok {
						values = append(values, str)
					}
				}
			}
		}
	default:
		return nil, false
	}

	clean := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		v = strings.TrimSpace(strings.Trim(v, `"'`))
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		clean = append(clean, v)
	}
	return clean, len(clean) > 0
}
