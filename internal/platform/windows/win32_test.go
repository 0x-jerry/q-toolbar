//go:build windows

package windows

import "testing"

func TestSliceSelection(t *testing.T) {
  cases := []struct {
    text       string
    start, end int
    want       string
    ok         bool
  }{
    {"hello world", 0, 5, "hello", true},
    {"hello world", 6, 11, "world", true},
    {"hello", 0, 5, "hello", true},
    // A selection that ends past the text we read cannot be trusted.
    {"hello", 0, 6, "", false},
    // An empty selection is no selection.
    {"hello", 2, 2, "", false},
    {"hello", 3, 2, "", false},
    {"hello", -1, 2, "", false},
    {"", 0, 0, "", false},
  }
  for _, c := range cases {
    got, ok := sliceSelection(c.text, c.start, c.end)
    if ok != c.ok || got != c.want {
      t.Fatalf("sliceSelection(%q,%d,%d) = %q,%v want %q,%v", c.text, c.start, c.end, got, ok, c.want, c.ok)
    }
  }
}

// Edit controls count in UTF-16 units, so offsets can split a surrogate pair.
func TestSliceSelectionCountsUTF16Units(t *testing.T) {
  // "a😀b" is four UTF-16 units: 'a', high, low, 'b'.
  if got, ok := sliceSelection("a😀b", 1, 3); !ok || got != "😀" {
    t.Fatalf("got %q,%v want the emoji", got, ok)
  }
  if got, ok := sliceSelection("a😀b", 0, 4); !ok || got != "a😀b" {
    t.Fatalf("got %q,%v want the whole string", got, ok)
  }
}

func TestEditLikeClass(t *testing.T) {
  yes := []string{"Edit", "EDIT", "TEdit", "RichEdit20W", "RICHEDIT50W", "richedit"}
  no := []string{"", "Scintilla", "Notepad", "Chrome_WidgetWin_1", "TEditX", "EditX"}
  for _, c := range yes {
    if !editLikeClass(c) {
      t.Fatalf("%q should count as an edit control", c)
    }
  }
  for _, c := range no {
    if editLikeClass(c) {
      t.Fatalf("%q should not count as an edit control", c)
    }
  }
}
