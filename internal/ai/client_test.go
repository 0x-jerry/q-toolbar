package ai

import (
  "context"
  "encoding/json"
  "errors"
  "fmt"
  "net/http"
  "net/http/httptest"
  "strings"
  "sync/atomic"
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func TestStreamDeltas(t *testing.T) {
  var got chatPayload
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/v1/chat/completions" {
      t.Errorf("unexpected path %s", r.URL.Path)
    }
    if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
      t.Error(err)
    }
    w.Header().Set("Content-Type", "text/event-stream")
    fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"think \"}}]}\n\n")
    fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n")
    fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n")
    fmt.Fprint(w, "data: [DONE]\n\n")
  }))
  defer server.Close()

  var deltas []Delta
  err := NewClient("").Stream(context.Background(), Request{
    BaseURL:       server.URL + "/v1",
    APIKey:        "secret",
    Model:         "test-model",
    ThinkingLevel: "high",
    Messages: []model.Message{
      {Role: model.RoleUser, Content: "hi"},
    },
  }, func(d Delta) { deltas = append(deltas, d) })
  if err != nil {
    t.Fatal(err)
  }

  if got.Model != "test-model" || !got.Stream || got.ReasoningEffort != "high" || got.EnableThinking == nil {
    t.Fatalf("unexpected payload: %+v", got)
  }
  if len(got.Messages) != 1 || got.Messages[0].Content != "hi" {
    t.Fatalf("unexpected messages: %+v", got.Messages)
  }

  want := []Delta{{Reasoning: "think "}, {Content: "Hel"}, {Content: "lo"}}
  if len(deltas) != len(want) {
    t.Fatalf("got %d deltas: %+v", len(deltas), deltas)
  }
  for i := range want {
    if deltas[i] != want[i] {
      t.Fatalf("delta %d = %+v, want %+v", i, deltas[i], want[i])
    }
  }
}

func TestRetriesWithoutThinkingField(t *testing.T) {
  var calls atomic.Int32
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    if calls.Add(1) == 1 {
      w.WriteHeader(http.StatusBadRequest)
      fmt.Fprint(w, `{"error":{"message":"Unrecognized request argument: enable_thinking"}}`)
      return
    }
    w.Header().Set("Content-Type", "text/event-stream")
    fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
    fmt.Fprint(w, "data: [DONE]\n\n")
  }))
  defer server.Close()

  var text strings.Builder
  err := NewClient("").Stream(context.Background(), Request{
    BaseURL: server.URL, Model: "m", ThinkingLevel: "medium",
    Messages: []model.Message{{Role: model.RoleUser, Content: "hi"}},
  }, func(d Delta) { text.WriteString(d.Content) })
  if err != nil {
    t.Fatal(err)
  }
  if text.String() != "ok" {
    t.Fatalf("got %q", text.String())
  }
  if calls.Load() != 2 {
    t.Fatalf("expected 2 calls, got %d", calls.Load())
  }
}

func TestStreamAbort(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/event-stream")
    fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n")
    w.(http.Flusher).Flush()
    <-r.Context().Done()
  }))
  defer server.Close()

  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  err := NewClient("").Stream(ctx, Request{
    BaseURL: server.URL, Model: "m",
    Messages: []model.Message{{Role: model.RoleUser, Content: "hi"}},
  }, func(d Delta) { cancel() })
  if err == nil {
    t.Fatal("expected an error after cancel")
  }
}

func TestHTTPError(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusUnauthorized)
    fmt.Fprint(w, "bad key")
  }))
  defer server.Close()

  err := NewClient("").Stream(context.Background(), Request{
    BaseURL: server.URL, Model: "m",
    Messages: []model.Message{{Role: model.RoleUser, Content: "hi"}},
  }, func(Delta) {})
  var httpErr *HTTPError
  if err == nil || !errors.As(err, &httpErr) || httpErr.Status != http.StatusUnauthorized {
    t.Fatalf("unexpected error: %v", err)
  }
}

func TestModels(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/v1/models" {
      t.Errorf("unexpected path %s", r.URL.Path)
    }
    fmt.Fprint(w, `{"data":[{"id":"b"},{"id":"a"},{"id":""}]}`)
  }))
  defer server.Close()

  models, err := NewClient("").Models(context.Background(), server.URL+"/v1", "")
  if err != nil {
    t.Fatal(err)
  }
  if len(models) != 2 || models[0] != "a" || models[1] != "b" {
    t.Fatalf("unexpected models: %v", models)
  }
}

func TestJoinURL(t *testing.T) {
  cases := map[[2]string]string{
    {"http://x/v1", "chat/completions"}: "http://x/v1/chat/completions",
    {"http://x/v1/", "/models"}:         "http://x/v1/models",
  }
  for in, want := range cases {
    if got := joinURL(in[0], in[1]); got != want {
      t.Fatalf("joinURL(%q,%q) = %q, want %q", in[0], in[1], got, want)
    }
  }
}
