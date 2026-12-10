//go:build windows

package windows

import (
  "errors"
  "strings"
  "sync"
  "sync/atomic"
  "time"
)

// captureRequest is one attempt to read the selection. A mouse gesture knows
// where it happened; a selection-changed event or a focus change does not, so
// the readers that need a point are skipped for it. reply answers an explicit
// request instead of emitting the text as a trigger.
type captureRequest struct {
  point    point
  hasPoint bool
  reason   string
  at       time.Time
  reply    func(string)
}

const (
  // dedupeWindow drops an immediate repeat of the text just emitted: a drag
  // reports itself through both the mouse hook and a selection-changed event.
  dedupeWindow = 800 * time.Millisecond
  // quietWindow is how long a selection must be still before an event-driven
  // capture reads it, so a drag or a held Shift+arrow does not read once per
  // character.
  quietWindow = 350 * time.Millisecond
  // emitWindow keeps the UI we just showed from summoning the next capture.
  emitWindow = 600 * time.Millisecond
  // selfWindow ignores captures for a moment whenever focus moves into or out
  // of our own windows: the app it returns to often re-raises its selection.
  selfWindow = 1200 * time.Millisecond
)

// The tier names appear in the log, so a machine that reads nothing can be
// traced to the reader that should have handled it.
const (
  tierFocus    = "uia-focus"
  tierAncestor = "uia-ancestor"
  tierPoint    = "uia-point"
  tierEdit     = "win32-edit"
  tierAccess   = "msaa"
)

// What asked for the read. The log prints it, and only a gesture retries: it
// is the one trigger where a lazily enabled provider has just been woken up.
const (
  reasonGesture  = "gesture"
  reasonEvent    = "event"
  reasonShortcut = "shortcut"
)

// explicit reports a request the user asked for with the shortcut, which the
// guards that keep the automatic triggers quiet must not drop.
func (r captureRequest) explicit() bool { return r.reason == reasonShortcut }

// admit applies the suppression the automatic triggers need. An explicit
// request skips it: the user pressed the shortcut and expects an answer.
func admit(req captureRequest, now time.Time) bool {
  return req.explicit() || !suppressed(now)
}

// ReadSelection reads the selection now, for the global shortcut, which
// arrives with no gesture behind it. The read runs on the worker, which owns
// the automation object; onText is not called when nothing is selected.
func ReadSelection(onText func(string)) {
  if onText == nil {
    return
  }
  requestCapture(captureRequest{reason: reasonShortcut, at: time.Now(), reply: onText})
}

// suppressUntil is a deadline in Unix nanoseconds, written from UIA callback
// threads and read by the worker.
var suppressUntil atomic.Int64

func suppressFor(d time.Duration) {
  until := time.Now().Add(d).UnixNano()
  for {
    cur := suppressUntil.Load()
    if cur >= until || suppressUntil.CompareAndSwap(cur, until) {
      return
    }
  }
}

func suppressed(now time.Time) bool { return now.UnixNano() < suppressUntil.Load() }

// normalizeSelection is the text the toolbar receives. UI Automation reports
// line breaks as "\r" and some providers pad with NULs.
func normalizeSelection(s string) string {
  s = strings.ReplaceAll(s, "\r\n", "\n")
  s = strings.ReplaceAll(s, "\r", "\n")
  s = strings.ReplaceAll(s, "\x00", "")
  return strings.TrimSpace(s)
}

// gate decides whether a freshly read selection should be shown.
type gate struct {
  mu   sync.Mutex
  last string
  at   time.Time
}

// Allow reports whether text should be emitted now, remembering it when it
// should. The zero gate allows the first text.
func (g *gate) Allow(text string, now time.Time) bool {
  if text == "" {
    return false
  }
  g.mu.Lock()
  defer g.mu.Unlock()
  if text == g.last && now.Sub(g.at) < dedupeWindow {
    return false
  }
  g.last, g.at = text, now
  return true
}

// selectionTier is one way of reading the selection, named for the log.
type selectionTier struct {
  name string
  read func() (string, error)
}

// firstSelection returns the first tier that reads something, in order. It
// reports errNoTextPattern only when every tier said that, so the worker can
// still retry a provider that is still building its tree.
func firstSelection(tiers []selectionTier) (text, tier string, err error) {
  var lastErr error
  noPattern := len(tiers) > 0

  for _, t := range tiers {
    raw, e := t.read()
    if e != nil {
      if e != errNoTextPattern {
        noPattern = false
      }
      lastErr = e
      continue
    }
    noPattern = false
    if s := normalizeSelection(raw); s != "" {
      return s, t.name, nil
    }
  }

  if noPattern {
    return "", "", errNoTextPattern
  }
  if lastErr != nil {
    return "", "", lastErr
  }
  return "", "", errNoSelection
}

// readSelectionAt reads the selection through every reader that can see it,
// in order of decreasing reliability.
func readSelectionAt(req captureRequest) (string, string, error) {
  if !initAutomation() {
    return "", "", errors.New("UI Automation unavailable")
  }

  tiers := []selectionTier{
    {name: tierFocus, read: readFocusedSelection},
    {name: tierAncestor, read: readAncestorSelection},
  }
  if req.hasPoint {
    p := req.point
    tiers = append(tiers, selectionTier{name: tierPoint, read: func() (string, error) {
      return readPointSelection(p)
    }})
  }
  tiers = append(tiers,
    selectionTier{name: tierEdit, read: readEditSelection},
    selectionTier{name: tierAccess, read: readAccessibleSelection},
  )
  return firstSelection(tiers)
}
