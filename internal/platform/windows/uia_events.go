//go:build windows

// The event-driven trigger: UIA reports every text selection change, which is
// the only way a keyboard selection can summon the toolbar.
package windows

import (
  "log"
  "sync/atomic"
  "syscall"
  "time"
  "unsafe"
)

var (
  selectionHandlerVtable = [4]uintptr{
    syscall.NewCallback(handlerQueryInterface),
    syscall.NewCallback(handlerAddRef),
    syscall.NewCallback(handlerRelease),
    syscall.NewCallback(handleAutomationEvent),
  }
  selectionHandler = struct{ vtable *[4]uintptr }{&selectionHandlerVtable}
)

var (
  // selectionEventAt is when the last selection-changed event arrived, in
  // Unix nanoseconds. The handler runs on a UIA thread, so this is all it
  // writes: no COM, no locks, no Win32 calls.
  selectionEventAt atomic.Int64
  // focusEventAt is when the last focus-changed event arrived.
  focusEventAt atomic.Int64
  // selectionEventsOn is the settings switch for the event-driven trigger.
  selectionEventsOn atomic.Bool
  // focusWasOurs remembers whether focus last landed in our own process.
  focusWasOurs atomic.Bool
)

// SetSelectionEvents turns the selection-changed trigger on or off.
func SetSelectionEvents(on bool) { selectionEventsOn.Store(on) }

func handleAutomationEvent(uintptr, uintptr, uintptr) uintptr {
  selectionEventAt.Store(time.Now().UnixNano())
  return sOK
}

// noteFocusEvent runs on a UIA thread and only records the time. Everything
// that needs Win32 calls happens on the pump, because a COM callback is not
// the place to be doing work.
func noteFocusEvent() {
  focusEventAt.Store(time.Now().UnixNano())
}

// startSelectionEvents registers the handler that reports text selection
// changes from every app. It must run on the worker, inside the apartment
// that owns the automation object.
func startSelectionEvents() {
  if automation == nil || automationRoot != nil {
    return
  }

  var root unsafe.Pointer
  if hr := comCall(automation, automationGetRootElement, uintptr(unsafe.Pointer(&root))); failed(hr) || root == nil {
    log.Printf("selection: GetRootElement hr=%#x", uint32(hr))
    return
  }
  // The root is kept for the process lifetime: the registration refers to it.
  automationRoot = root

  hr := comCall(automation, automationAddAutomationEventHandler,
    uiaTextSelectionChangedEventID, uintptr(root), treeScopeSubtree, 0,
    uintptr(unsafe.Pointer(&selectionHandler)))
  if failed(hr) {
    log.Printf("selection: AddAutomationEventHandler hr=%#x", uint32(hr))
    return
  }
  logVerbosef("selection: selection-changed handler registered")
}

// noteFocusChange runs on the pump. Focus moving into or out of our own
// windows makes the app it returns to re-raise its selection, which must not
// reopen the toolbar.
func noteFocusChange() {
  if ownWindowFocused() {
    focusWasOurs.Store(true)
    suppressFor(selfWindow)
    return
  }
  if focusWasOurs.Swap(false) {
    suppressFor(selfWindow)
  }
}

// pumpState turns a burst of selection-changed events into one read. It is
// kept apart from the goroutine so the timing rules can be tested.
type pumpState struct {
  // event is when the newest event arrived, in Unix nanoseconds.
  event int64
  // read is the newest event already read, so it is not read twice.
  read int64
}

// due reports whether the newest event should be read now: it must have been
// still for quietWindow, no drag may be running, and the keyboard must be
// quiet too, because every caret move while typing raises this event.
func (p *pumpState) due(now time.Time, idle time.Duration, held bool) bool {
  if p.event == 0 || p.event == p.read {
    return false
  }
  if now.Sub(time.Unix(0, p.event)) < quietWindow {
    return false
  }
  return !held && idle >= quietWindow
}

// handled marks the newest event as read.
func (p *pumpState) handled() { p.read = p.event }

// mouseWindow is how long after a click a selection-changed event is taken to
// be the mouse's, not the keyboard's. A drag raises the event too, so with the
// gesture trigger off this is what keeps a drag from summoning the toolbar
// through the event path instead.
const mouseWindow = 1500 * time.Millisecond

// mouseMade reports whether a selection-changed event belongs to a click or a
// drag rather than to the keyboard.
func mouseMade(now time.Time, lastMouse int64) bool {
  if lastMouse == 0 {
    return false
  }
  return now.Sub(time.Unix(0, lastMouse)) < mouseWindow
}

// eventPump reads the selection once a burst of selection-changed events has
// settled, which is what catches selections made from the keyboard.
func eventPump() {
  ticker := time.NewTicker(100 * time.Millisecond)
  defer ticker.Stop()

  var state pumpState
  var focus int64
  for range ticker.C {
    // A focus change costs no COM work, and it decides whether the toolbar we
    // just showed can summon itself again.
    if at := focusEventAt.Load(); at != 0 && at != focus {
      focus = at
      noteFocusChange()
    }

    state.event = selectionEventAt.Load()
    if !selectionEventsOn.Load() {
      state.handled()
      continue
    }
    if !state.due(time.Now(), idleSince(), leftButtonDown()) {
      // Not yet: a drag is still running, or the user is still typing and
      // this event is a caret move. The next tick tries again, because the
      // event is only marked handled once it is actually read.
      continue
    }
    if gesturesOff.Load() && mouseMade(time.Now(), lastMouseAt.Load()) {
      // The mouse trigger is off, and this selection came from the mouse.
      state.handled()
      continue
    }
    state.handled()
    requestCapture(captureRequest{reason: reasonEvent, at: time.Now()})
  }
}
