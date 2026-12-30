package commitmsg

import (
	"strings"
	"testing"
)

func TestParseCandidates(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "object c1..c5",
			raw:  `{"c1":"feat(a): x","c2":"fix(b): y"}`,
			want: []string{"feat(a): x", "fix(b): y"},
		},
		{
			name: "markdown fenced with surrounding prose",
			raw:  "Here are messages:\n```json\n{\"c1\": \"docs: update readme\"}\n```\nDone",
			want: []string{"docs: update readme"},
		},
		{
			name: "json array",
			raw:  `["chore: bump deps", "chore: bump deps", "test: add cases"]`,
			want: []string{"chore: bump deps", "test: add cases"},
		},
		{
			name: "prose around json",
			raw:  `Sure! {"c2":"fix(ui): two","c1":"fix(ui): one"} hope this helps`,
			want: []string{"fix(ui): one", "fix(ui): two"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCandidates(tt.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseCandidatesInvalid(t *testing.T) {
	if _, err := ParseCandidates("not json at all"); err == nil {
		t.Fatal("expected error")
	}
}

func TestBuildPromptTruncatesHugeDiff(t *testing.T) {
	p := BuildPrompt(strings.Repeat("a", MaxDiffBytes+500), "en")
	if !strings.Contains(p, "truncated due to size") {
		t.Fatal("expected truncation notice")
	}
}
