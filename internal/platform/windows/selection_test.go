//go:build windows

package windows

import (
  "errors"
  "testing"
  "time"
)

func TestNormalizeSelection(t *testing.T) {
  cases := map[string]string{
    "  plain text  ":        "plain text",
    "line one\r\nline two":  "line one\nline two",
    "line one\rline two":    "line one\nline two",
    "nul\x00byte":           "nulbyte",
    "\r\n\t \r\n":           "",
    "":                      "",
    "keep  inner  spacing":  "keep  inner  spacing",
    "trailing newline\r\n":  "trailing newline",
  }
  for in, want := range cases {
    if got := normalizeSelection(in); got != want {
      t.Fatalf("normalizeSelection(%q) = %q, want %q", in, got, want)
    }
  }
}

func TestGateDropsRepeatsWithinWindow(t *testing.T) {
  var g gate
  now := time.Now()
  if !g.Allow("hello", now) {
    t.Fatal("the first text should pass")
  }
  if g.Allow("hello", now.Add(dedupeWindow/2)) {
    t.Fatal("the same text inside the window should be dropped")
  }
  if !g.Allow("hello", now.Add(dedupeWindow+time.Millisecond)) {
    t.Fatal("the same text after the window should pass again")
  }
}

func TestGateKeepsDifferentText(t *testing.T) {
  var g gate
  now := time.Now()
  if !g.Allow("one", now) {
    t.Fatal("first text should pass")
  }
  if !g.Allow("two", now.Add(10*time.Millisecond)) {
    t.Fatal("different text should pass at once")
  }
}

func TestGateRejectsEmpty(t *testing.T) {
  var g gate
  if g.Allow("", time.Now()) {
    t.Fatal("empty text should never pass")
  }
}

func TestFirstSelectionPrefersFirstTier(t *testing.T) {
  tiers := []selectionTier{
    {name: tierFocus, read: func() (string, error) { return "", errNoTextPattern }},
    {name: tierPoint, read: func() (string, error) { return "from point", nil }},
    {name: tierAccess, read: func() (string, error) { return "from msaa", nil }},
  }
  text, tier, err := firstSelection(tiers)
  if err != nil || text != "from point" || tier != tierPoint {
    t.Fatalf("got %q/%s/%v, want %q/%s", text, tier, err, "from point", tierPoint)
  }
}

func TestFirstSelectionSkipsEmptySuccess(t *testing.T) {
  tiers := []selectionTier{
    {name: tierFocus, read: func() (string, error) { return "   ", nil }},
    {name: tierPoint, read: func() (string, error) { return "real", nil }},
  }
  text, tier, err := firstSelection(tiers)
  if err != nil || text != "real" || tier != tierPoint {
    t.Fatalf("got %q/%s/%v", text, tier, err)
  }
}

// A provider that is still building its tree reports no text pattern at all;
// the worker uses that to retry after a short pause.
func TestFirstSelectionReportsNoTextPattern(t *testing.T) {
  tiers := []selectionTier{
    {name: tierFocus, read: func() (string, error) { return "", errNoTextPattern }},
    {name: tierPoint, read: func() (string, error) { return "", errNoTextPattern }},
  }
  if _, _, err := firstSelection(tiers); err != errNoTextPattern {
    t.Fatalf("err = %v, want errNoTextPattern", err)
  }
}

func TestFirstSelectionReportsOtherErrors(t *testing.T) {
  boom := errors.New("boom")
  tiers := []selectionTier{
    {name: tierFocus, read: func() (string, error) { return "", errNoTextPattern }},
    {name: tierPoint, read: func() (string, error) { return "", boom }},
  }
  if _, _, err := firstSelection(tiers); err != boom {
    t.Fatalf("err = %v, want boom", err)
  }
}

func TestFirstSelectionWithNoTiers(t *testing.T) {
  if _, _, err := firstSelection(nil); err == nil {
    t.Fatal("no tiers should report an error")
  }
}

func TestSuppressWindow(t *testing.T) {
  suppressUntil.Store(0)
  defer suppressUntil.Store(0)

  if suppressed(time.Now()) {
    t.Fatal("nothing is suppressed to begin with")
  }
  suppressFor(50 * time.Millisecond)
  if !suppressed(time.Now()) {
    t.Fatal("a fresh suppression should hold")
  }
  time.Sleep(60 * time.Millisecond)
  if suppressed(time.Now()) {
    t.Fatal("the suppression should have expired")
  }
}

// A shorter suppression must not shorten a longer one already in place.
func TestSuppressKeepsTheLaterDeadline(t *testing.T) {
  suppressUntil.Store(0)
  defer suppressUntil.Store(0)

  suppressFor(time.Second)
  suppressFor(time.Millisecond)
  if !suppressed(time.Now().Add(500 * time.Millisecond)) {
    t.Fatal("a shorter suppression overwrote the longer one")
  }
}

// The shortcut is the user asking, so the window that keeps the automatic
// triggers quiet must not swallow it.
func TestAdmitLetsTheShortcutThroughASuppression(t *testing.T) {
  suppressUntil.Store(0)
  defer suppressUntil.Store(0)
  suppressFor(time.Second)

  now := time.Now()
  if admit(captureRequest{reason: reasonEvent}, now) {
    t.Fatal("a suppressed event request should be dropped")
  }
  if !admit(captureRequest{reason: reasonShortcut}, now) {
    t.Fatal("the shortcut should be read even while suppressed")
  }
}
