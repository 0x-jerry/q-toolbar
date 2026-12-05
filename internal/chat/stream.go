package chat

import (
  "context"
  "errors"
  "log"
  "strings"
  "time"

  "github.com/0x-jerry/q-toolbar/internal/ai"
)

func (s *Session) stream(ctx context.Context, generation int, chatID, assistantID int64, request ai.Request) {
  var content, reasoning strings.Builder
  lastFlush := time.Now()

  flush := func() {
    if err := s.deps.Store.UpdateMessage(context.Background(), assistantID, content.String(), reasoning.String()); err != nil {
      log.Printf("save message: %v", err)
    }
  }

  err := s.deps.Stream(ctx, request, func(d ai.Delta) {
    content.WriteString(d.Content)
    reasoning.WriteString(d.Reasoning)

    if time.Since(lastFlush) > 250*time.Millisecond {
      lastFlush = time.Now()
      flush()
    }

    text, thought := content.String(), reasoning.String()
    s.deps.Update(func() {
      if s.generation != generation || len(s.messages) == 0 {
        return
      }
      last := &s.messages[len(s.messages)-1]
      last.Content = text
      last.Reasoning = thought
    })
  })
  flush()

  s.deps.Update(func() {
    if s.generation != generation {
      return
    }
    s.streaming = false
    s.cancel = nil
    if err != nil && !errors.Is(err, context.Canceled) {
      s.err = err.Error()
    }
  })
  s.deps.Store.TouchChat(context.Background(), chatID)
  s.deps.Changed()
}
