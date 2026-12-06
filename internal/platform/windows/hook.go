//go:build windows

// Package windows is the Windows half of the platform seam: a low-level mouse
// hook, and the focused element's selected text read through UI Automation.
// It must not import internal/platform, which wires it.
package windows

import (
  "log"
  "runtime"
  "strings"
  "sync"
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
  user32   = windows.NewLazySystemDLL("user32.dll")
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
  hookJobs      chan struct{}
  hookOnText    func(string)
  hookState     clickState
  hookMu        sync.Mutex
  hookCb        uintptr
  hookOnRelease func(x, y int, at time.Time)
  releaseJobs   chan release
)

// Start installs a low-level mouse hook and reports selected text.
// The hook callback only classifies the gesture; UI Automation runs on
// another goroutine so a slow app can never stall the mouse.
func Start(onSelect func(string)) {
  hookOnce.Do(func() {
    hookOnText = onSelect
    hookJobs = make(chan struct{}, 1)
    go worker()
    go loop()
  })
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
      hookMu.Lock()
      hookState.Press(p, time.Now())
      hookMu.Unlock()
    case wmLeftButtonUp:
      now := time.Now()
      hookMu.Lock()
      trigger := hookState.Release(p, now)
      releases := releaseJobs
      hookMu.Unlock()
      if trigger {
        select {
        case hookJobs <- struct{}{}:
        default:
        }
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

  for range hookJobs {
    log.Printf("selection: gesture triggered")
    if ownWindowFocused() {
      log.Printf("selection: skipped, own window focused")
      continue
    }
    text, err := readSelection()
    if err == errNoTextPattern {
      // A lazily enabled provider builds its tree asynchronously; the
      // click that woke it up usually finds nothing yet.
      time.Sleep(150 * time.Millisecond)
      text, err = readSelection()
    }
    if err != nil {
      log.Printf("selection: %v", err)
      continue
    }
    text = strings.TrimSpace(text)
    if text == "" || hookOnText == nil {
      log.Printf("selection: skipped, empty text")
      continue
    }
    logVerbosef("selection: emitting %q", text)
    hookOnText(text)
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
