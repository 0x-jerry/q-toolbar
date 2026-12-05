package ai

import (
  "bufio"
  "encoding/json"
  "errors"
  "io"
  "strings"
)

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
