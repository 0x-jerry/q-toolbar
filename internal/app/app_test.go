package app

import (
	"testing"
	"time"

	"github.com/0x-jerry/q-toolbar/internal/model"
)

func TestGroupFor(t *testing.T) {
	now := time.Now()
	startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	cases := []struct {
		name string
		ts   time.Time
		want string
	}{
		{"today", now, "today"},
		{"yesterday", startToday.Add(-time.Hour), "yesterday"},
		{"earlier", startToday.AddDate(0, 0, -3), "earlier"},
	}
	for _, tc := range cases {
		if got := groupFor(tc.ts.Unix()); got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTitleFor(t *testing.T) {
	prompt := model.Prompt{Name: "Explain"}
	if got := titleFor(prompt, "  "); got != "Explain" {
		t.Fatalf("got %q", got)
	}
	if got := titleFor(prompt, "one\ntwo"); got != "Explain - one two" {
		t.Fatalf("got %q", got)
	}

	long := ""
	for i := 0; i < 60; i++ {
		long += "a"
	}
	if got := titleFor(prompt, long); len([]rune(got)) != len("Explain - ")+41 {
		t.Fatalf("long title not truncated: %q", got)
	}
}

func TestAPIMessagesDropsStreamingPlaceholder(t *testing.T) {
	s := &chatSession{
		prompt: model.Prompt{Instruction: "be brief"},
		messages: []model.Message{
			{Role: model.RoleUser, Content: "hi"},
			{Role: model.RoleAssistant, Content: ""},
		},
	}

	got := apiMessages(s)
	if len(got) != 2 {
		t.Fatalf("got %d messages: %+v", len(got), got)
	}
	if got[0].Role != "system" || got[0].Content != "be brief" {
		t.Fatalf("missing system instruction: %+v", got[0])
	}
	if got[1].Role != model.RoleUser || got[1].Content != "hi" {
		t.Fatalf("unexpected user message: %+v", got[1])
	}
}

func TestModelAndThinkingFallback(t *testing.T) {
	provider := model.Provider{Model: "provider-model", ThinkingLevel: "low"}

	if got := modelFor(model.Prompt{}, provider); got != "provider-model" {
		t.Fatalf("got %q", got)
	}
	if got := modelFor(model.Prompt{ModelOverride: "prompt-model"}, provider); got != "prompt-model" {
		t.Fatalf("got %q", got)
	}
	if got := thinkingFor(model.Prompt{}, provider); got != "low" {
		t.Fatalf("got %q", got)
	}
	if got := thinkingFor(model.Prompt{ThinkingLevel: "high"}, provider); got != "high" {
		t.Fatalf("got %q", got)
	}
}

func TestLabelIDRoundTrip(t *testing.T) {
	ids := []string{"", "en", "zh"}
	labels := []string{"System", "English", "中文"}

	if got := labelFor(ids, labels, "zh"); got != "中文" {
		t.Fatalf("got %q", got)
	}
	if got := idFor(labels, ids, "English"); got != "en" {
		t.Fatalf("got %q", got)
	}
	if got := labelFor(ids, labels, "unknown"); got != "System" {
		t.Fatalf("unknown id should fall back to the first label, got %q", got)
	}
}
