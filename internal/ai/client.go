package ai

import (
  "bufio"
  "bytes"
  "context"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "sort"
  "strings"
  "time"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

type Delta struct {
  Content   string
  Reasoning string
}

type Request struct {
  BaseURL       string
  APIKey        string
  Model         string
  ThinkingLevel string
  Messages      []model.Message
}

type Client struct {
  http *http.Client
}

func NewClient(proxy string) *Client {
  transport := http.DefaultTransport.(*http.Transport).Clone()
  transport.ResponseHeaderTimeout = 60 * time.Second
  if proxy != "" {
    if u, err := url.Parse(proxy); err == nil && u.Host != "" {
      transport.Proxy = http.ProxyURL(u)
    }
  }
  return &Client{http: &http.Client{Transport: transport}}
}

type HTTPError struct {
  Status int
  Body   string
}

func (e *HTTPError) Error() string {
  body := strings.TrimSpace(e.Body)
  if len(body) > 400 {
    body = body[:400]
  }
  return fmt.Sprintf("provider returned %d: %s", e.Status, body)
}

func (c *Client) Stream(ctx context.Context, req Request, onDelta func(Delta)) error {
  emitted := false
  wrap := func(d Delta) {
    emitted = true
    onDelta(d)
  }
  err := c.stream(ctx, req, true, wrap)
  if err != nil && !emitted && needsRetryWithoutThinkingField(err) {
    return c.stream(ctx, req, false, wrap)
  }
  return err
}

func needsRetryWithoutThinkingField(err error) bool {
  var httpErr *HTTPError
  if !errors.As(err, &httpErr) || (httpErr.Status != http.StatusBadRequest && httpErr.Status != http.StatusUnprocessableEntity) {
    return false
  }
  return strings.Contains(httpErr.Body, "enable_thinking")
}

type chatMessage struct {
  Role    string `json:"role"`
  Content string `json:"content"`
}

type chatPayload struct {
  Model           string         `json:"model"`
  Messages        []chatMessage  `json:"messages"`
  Stream          bool           `json:"stream"`
  StreamOptions   map[string]any `json:"stream_options,omitempty"`
  EnableThinking  *bool          `json:"enable_thinking,omitempty"`
  ReasoningEffort string         `json:"reasoning_effort,omitempty"`
}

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

type streamChunk struct {
  Choices []struct {
    Delta struct {
      Content          string `json:"content"`
      ReasoningContent string `json:"reasoning_content"`
      Reasoning        string `json:"reasoning"`
    } `json:"delta"`
  } `json:"choices"`
  Error *struct {
    Message string `json:"message"`
  } `json:"error"`
}

func readStream(r io.Reader, onDelta func(Delta)) error {
  scanner := bufio.NewScanner(r)
  scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

  for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    if line == "" || strings.HasPrefix(line, ":") {
      continue
    }
    data, ok := strings.CutPrefix(line, "data:")
    if !ok {
      continue
    }
    data = strings.TrimSpace(data)
    if data == "[DONE]" {
      return nil
    }

    var chunk streamChunk
    if err := json.Unmarshal([]byte(data), &chunk); err != nil {
      continue
    }
    if chunk.Error != nil && chunk.Error.Message != "" {
      return errors.New(chunk.Error.Message)
    }
    for _, choice := range chunk.Choices {
      reasoning := choice.Delta.ReasoningContent
      if reasoning == "" {
        reasoning = choice.Delta.Reasoning
      }
      if choice.Delta.Content == "" && reasoning == "" {
        continue
      }
      onDelta(Delta{Content: choice.Delta.Content, Reasoning: reasoning})
    }
  }
  return scanner.Err()
}

func joinURL(base, path string) string {
  return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}

type modelList struct {
  Data []struct {
    ID string `json:"id"`
  } `json:"data"`
}

func (c *Client) Models(ctx context.Context, baseURL, apiKey string) ([]string, error) {
  req, err := http.NewRequestWithContext(ctx, http.MethodGet, joinURL(baseURL, "models"), nil)
  if err != nil {
    return nil, err
  }
  if apiKey != "" {
    req.Header.Set("Authorization", "Bearer "+apiKey)
  }

  resp, err := c.http.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode < 200 || resp.StatusCode > 299 {
    data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
    return nil, &HTTPError{Status: resp.StatusCode, Body: string(data)}
  }

  var list modelList
  if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
    return nil, err
  }
  out := make([]string, 0, len(list.Data))
  for _, m := range list.Data {
    if m.ID != "" {
      out = append(out, m.ID)
    }
  }
  sort.Strings(out)
  return out, nil
}
