package ai

import (
  "context"
  "encoding/json"
  "io"
  "net/http"
  "sort"
)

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
