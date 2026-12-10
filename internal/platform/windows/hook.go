//go:build windows

// Package windows is the Windows half of the platform seam: a low-level mouse
// hook and a UI Automation event handler that notice selections, and the
// readers that turn one into text. It must not import internal/platform,
// which wires it.
package windows

import (
  "log"
  "runtime"
  "sync"
  "sync/atomic"
  "syscall"
  "time"
  "unsafe"

  "golang.org/x/sys/windows"
)

const (
  whMouseLL        = 14
  wmLeftButtonDown = 0x0201
  wmLeftButtonUp   = 0x0202
)

var (
  procHook = user32.NewProc("SetWindowsHookExW")
  procNext = user32.NewProc("CallNextHookEx")
  procGet  = user32.NewProc("GetMessageW")
  procXlat = user32.NewProc("TranslateMessage")
  procDisp = user32.NewProc("DispatchMessageW")
  procPos  = user32.NewProc("GetCursorPos")
)

type mousePoint struct{ X, Y int32 }

type windowMessage struct {
  hwnd     uintptr
  message  uint32
  wParam   uintptr
  lParam   uintptr
  time     uint32
  pt       mousePoint
  lPrivate uint32
}

type release struct {
  x, y int
  at   time.Time
}

var (
  hookOnce      sync.Once
  hookJobs      chan captureRequest
  hookOnText    func(string)
  hookState     clickState
  hookMu        sync.Mutex
  hookCb        uintptr
  hookOnRelease func(x, y int, at time.Time)
  releaseJobs   chan release
  captureGate   gate

  // gesturesOff is the settings switch for the mouse trigger. The zero value
  // leaves gestures on, so nothing has to arm it before the first click.
  gesturesOff atomic.Bool
  // lastMouseAt is when a left button was last pressed or released, in Unix
  // nanoseconds. The event pump reads it to tell a drag from a keyboard
  // selection, which raises the same UIA event.
  lastMouseAt atomic.Int64
)

// SetGesture turns the mouse trigger on or off. The hook stays installed
// either way: the toolbar still needs the releases to dismiss itself.
func SetGesture(on bool) { gesturesOff.Store(!on) }

// Start installs a low-level mouse hook and a UI Automation selection-changed
// handler, and reports selected text. The hook callback only classifies the
// gesture; every read runs on another goroutine so a slow app can never stall
// the mouse or a UIA callback.
func Start(onSelect func(string)) {
  hookOnce.Do(func() {
    hookOnText = onSelect
    hookJobs = make(chan captureRequest, 4)
    go worker()
    go eventPump()
    go loop()
  })
}

// requestCapture queues a read, replacing one already queued: only the newest
// gesture matters.
func requestCapture(req captureRequest) {
  jobs := hookJobs
  if jobs == nil {
    return
  }
  select {
  case jobs <- req:
  default:
    select {
    case <-jobs:
    default:
    }
    select {
    case jobs <- req:
    default:
    }
  }
}

// OnRelease reports every left-button release, wherever it happens, so a
// window shown at the cursor can tell a click on it from a click away.
func OnRelease(fn func(x, y int, at time.Time)) {
  hookMu.Lock()
  defer hookMu.Unlock()
  hookOnRelease = fn
  if releaseJobs == nil {
    releaseJobs = make(chan release, 8)
    go releaseWorker(releaseJobs)
  }
}

func releaseWorker(jobs <-chan release) {
  for ev := range jobs {
    hookMu.Lock()
    fn := hookOnRelease
    hookMu.Unlock()
    if fn != nil {
      fn(ev.x, ev.y, ev.at)
    }
  }
}

func loop() {
  runtime.LockOSThread()
  defer runtime.UnlockOSThread()

  hookCb = syscall.NewCallback(mouseProc)
  h, _, err := procHook.Call(whMouseLL, hookCb, 0, 0)
  if h == 0 {
    log.Printf("selection: SetWindowsHookEx failed: %v", err)
    return
  }

  var msg windowMessage
  for {
    ret, _, _ := procGet.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
    if int32(ret) <= 0 {
      return
    }
    procXlat.Call(uintptr(unsafe.Pointer(&msg)))
    procDisp.Call(uintptr(unsafe.Pointer(&msg)))
  }
}

func mouseProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
  if nCode < 0 {
    r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
    return r
  }

  if p, ok := cursorPos(); ok {
    switch wParam {
    case wmLeftButtonDown:
      now := time.Now()
      lastMouseAt.Store(now.UnixNano())
      hookMu.Lock()
      hookState.Press(p, now)
      hookMu.Unlock()
    case wmLeftButtonUp:
      now := time.Now()
      lastMouseAt.Store(now.UnixNano())
      hookMu.Lock()
      trigger := hookState.Release(p, now)
      releases := releaseJobs
      hookMu.Unlock()
      if trigger && !gesturesOff.Load() {
        requestCapture(captureRequest{
          point:    p,
          hasPoint: true,
          reason:   reasonGesture,
          at:       now,
        })
      }
      if releases != nil {
        select {
        case releases <- release{x: p.X, y: p.Y, at: now}:
        default:
        }
      }
    }
  }

  r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
  return r
}

func cursorPos() (point, bool) {
  var p mousePoint
  r, _, _ := procPos.Call(uintptr(unsafe.Pointer(&p)))
  return point{int(p.X), int(p.Y)}, r != 0
}

func worker() {
  runtime.LockOSThread()
  defer runtime.UnlockOSThread()

  if err := windows.CoInitializeEx(0, coinitApartment); err != nil {
    log.Printf("selection: CoInitializeEx: %v", err)
    return
  }
  initAutomation()

  for req := range hookJobs {
    if !admit(req, time.Now()) {
      logVerbosef("selection: skipped, suppressed (%s)", req.reason)
      continue
    }
    if ownWindowFocused() {
      logVerbosef("selection: skipped, own window focused (%s)", req.reason)
      continue
    }

    text, tier, err := readSelectionAt(req)
    if err != nil && req.reason == reasonGesture {
      // A lazily enabled provider builds its tree asynchronously; the
      // click that woke it up usually finds nothing yet.
      time.Sleep(150 * time.Millisecond)
      text, tier, err = readSelectionAt(req)
    }
    if err != nil {
      // "Nothing selected" is the ordinary outcome of a click or a caret move;
      // anything else is a reader that should have worked and did not.
      if err == errNoTextPattern || err == errNoSelection {
        logVerbosef("selection: nothing selected (%s)", req.reason)
      } else {
        log.Printf("selection: %v (%s)", err, req.reason)
      }
      continue
    }
    if text == "" {
      logVerbosef("selection: skipped, empty text (%s)", req.reason)
      continue
    }
    if !req.explicit() && !captureGate.Allow(text, time.Now()) {
      logVerbosef("selection: skipped, repeat (%s)", req.reason)
      continue
    }

    suppressFor(emitWindow)
    logVerbosef("selection: read in %s (%s)", time.Since(req.at).Round(time.Millisecond), req.reason)
    logSelectionResult(tier, req.reason, text)
    if req.reply != nil {
      req.reply(text)
      continue
    }
    if hookOnText != nil {
      hookOnText(text)
    }
  }
}

func ownWindowFocused() bool {
  hwnd := windows.GetForegroundWindow()
  if hwnd == 0 {
    return false
  }
  var pid uint32
  windows.GetWindowThreadProcessId(hwnd, &pid)
  return pid == windows.GetCurrentProcessId()
}
