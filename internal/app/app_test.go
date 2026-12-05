package app

import (
  "testing"
  "time"

  "github.com/egoist/mygo"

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

func TestInsideToolbarBounds(t *testing.T) {
  r := mygo.Rectangle{X: 100, Y: 200, Width: 200, Height: 56}

  cases := []struct {
    name string
    x, y int
    want bool
  }{
    {"middle", 150, 220, true},
    {"top left corner", 100, 200, true},
    {"just past the right edge", 300, 220, false},
    {"just past the bottom edge", 150, 256, false},
    {"left of it", 99, 220, false},
    {"above it", 150, 199, false},
  }
  for _, tc := range cases {
    if got := inside(r, tc.x, tc.y); got != tc.want {
      t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
    }
  }
}

func TestInsetLeavesTheToolbarRow(t *testing.T) {
  r := mygo.Rectangle{X: 100, Y: 200, Width: 232, Height: 62}

  got := inset(r, 16)
  want := mygo.Rectangle{X: 116, Y: 216, Width: 200, Height: 30}
  if got != want {
    t.Fatalf("got %+v, want %+v", got, want)
  }
}
