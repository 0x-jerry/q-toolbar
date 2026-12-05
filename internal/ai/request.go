package ai

import (
  "bytes"
  "context"
  "encoding/json"
  "io"
  "net/http"
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (c *Client) stream(ctx context.Context, req Request, includeThinking bool, onDelta func(Delta)) error {
  payload := chatPayload{
    Model:         req.Model,
    Stream:        true,
    StreamOptions: map[string]any{"include_usage": true},
  }
  for _, m := range req.Messages {
    payload.Messages = append(payload.Messages, chatMessage{Role: m.Role, Content: m.Content})
  }
  level := model.NormalizeThinking(req.ThinkingLevel)
  if level != "none" {
    payload.ReasoningEffort = level
    if includeThinking {
      enabled := true
      payload.EnableThinking = &enabled
    }
  }

  body, err := json.Marshal(payload)
  if err != nil {
    return err
  }

  httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, joinURL(req.BaseURL, "chat/completions"), bytes.NewReader(body))
  if err != nil {
    return err
  }
  httpReq.Header.Set("Content-Type", "application/json")
  httpReq.Header.Set("Accept", "text/event-stream")
  if req.APIKey != "" {
    httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)
  }

  resp, err := c.http.Do(httpReq)
  if err != nil {
    return err
  }
  defer resp.Body.Close()

  if resp.StatusCode < 200 || resp.StatusCode > 299 {
    data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
    return &HTTPError{Status: resp.StatusCode, Body: string(data)}
  }

  return readStream(resp.Body, onDelta)
}

func joinURL(base, path string) string {
  return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}
