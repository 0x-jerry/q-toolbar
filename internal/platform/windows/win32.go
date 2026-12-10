//go:build windows

package windows

import (
  "errors"
  "strings"
  "time"
  "unicode/utf16"
  "unsafe"

  "golang.org/x/sys/windows"
)

var (
  user32   = windows.NewLazySystemDLL("user32.dll")
  kernel32 = windows.NewLazySystemDLL("kernel32.dll")

  procGetAncestor         = user32.NewProc("GetAncestor")
  procWindowFromPoint     = user32.NewProc("WindowFromPoint")
  procSendMessageTimeout  = user32.NewProc("SendMessageTimeoutW")
  procGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
  procGetLastInputInfo    = user32.NewProc("GetLastInputInfo")
  procGetTickCount        = kernel32.NewProc("GetTickCount")
)

const (
  gaParent = 1
  gaRoot   = 2

  // maxWindowChain bounds how far up from the window at the point the
  // readers climb: render or edit window, its container, then the frame.
  maxWindowChain = 3

  smtoBlock       = 0x0001
  smtoAbortIfHung = 0x0002
  sendTimeout     = 100 // milliseconds

  vkLeftButton = 0x01
  wmGetText    = 0x000D
  emGetSel     = 0x00B0

  // maxEditText bounds one cross-process WM_GETTEXT read. A control holding
  // more text than this cannot have its selection offsets trusted.
  maxEditText = 16384
)

// caretWindow is the control that owns the caret in the foreground thread, or
// the focused window when no caret is shown.
func caretWindow() uintptr {
  info := windows.GUIThreadInfo{Size: uint32(unsafe.Sizeof(windows.GUIThreadInfo{}))}
  if err := windows.GetGUIThreadInfo(0, &info); err != nil {
    return 0
  }
  if info.CaretHandle != 0 {
    return uintptr(info.CaretHandle)
  }
  return uintptr(info.Focus)
}

func rootWindow(hwnd uintptr) uintptr {
  if hwnd == 0 {
    return 0
  }
  r, _, _ := procGetAncestor.Call(hwnd, gaRoot)
  if r == 0 {
    return hwnd
  }
  return r
}

// parentWindow is the window's parent in the window tree, not the UIA tree.
func parentWindow(hwnd uintptr) uintptr {
  if hwnd == 0 {
    return 0
  }
  r, _, _ := procGetAncestor.Call(hwnd, gaParent)
  return r
}

// windowFromPoint is the deepest window at a screen point. POINT is 8 bytes,
// which the x64 calling convention passes in a single register.
func windowFromPoint(p point) uintptr {
  packed := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
  r, _, _ := procWindowFromPoint.Call(packed)
  return r
}

// windowOwnedByUs reports whether a window belongs to this process. Our own
// windows are WebView2 surfaces, and reading them back would only ever find
// the toolbar the user is looking at.
func windowOwnedByUs(hwnd uintptr) bool {
  if hwnd == 0 {
    return false
  }
  var pid uint32
  windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
  return pid == windows.GetCurrentProcessId()
}

// targetWindow is the top-level window the legacy readers look at.
func targetWindow() uintptr {
  if hwnd := caretWindow(); hwnd != 0 {
    return rootWindow(hwnd)
  }
  return rootWindow(uintptr(windows.GetForegroundWindow()))
}

func className(hwnd uintptr) string {
  var buf [256]uint16
  n, err := windows.GetClassName(windows.HWND(hwnd), &buf[0], int32(len(buf)))
  if err != nil || n == 0 {
    return ""
  }
  return windows.UTF16ToString(buf[:n])
}

// editLikeClass reports whether a window class is a plain edit control, the
// only kind whose selection offsets can be read across processes.
func editLikeClass(class string) bool {
  class = strings.ToLower(class)
  return class == "edit" || class == "tedit" || strings.HasPrefix(class, "richedit")
}

// windowText reads a control's text. WM_GETTEXT is marshalled by the system,
// so this works across processes where GetWindowText would return nothing.
func windowText(hwnd uintptr) (string, error) {
  buf := make([]uint16, maxEditText)
  var result uintptr
  r, _, callErr := procSendMessageTimeout.Call(
    hwnd, wmGetText, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])),
    smtoAbortIfHung|smtoBlock, sendTimeout, uintptr(unsafe.Pointer(&result)),
  )
  if r == 0 {
    return "", errors.New("WM_GETTEXT failed: " + callErr.Error())
  }
  n := int(result)
  if n < 0 || n > len(buf) {
    n = len(buf)
  }
  return windows.UTF16ToString(buf[:n]), nil
}

// editSelection reads an edit control's selection offsets. EM_GETSEL returns
// them packed in one word, so no pointer crosses the process boundary.
func editSelection(hwnd uintptr) (int, int, error) {
  var result uintptr
  r, _, callErr := procSendMessageTimeout.Call(
    hwnd, emGetSel, 0, 0, smtoAbortIfHung|smtoBlock, sendTimeout,
    uintptr(unsafe.Pointer(&result)),
  )
  if r == 0 {
    return 0, 0, errors.New("EM_GETSEL failed: " + callErr.Error())
  }
  return int(uint16(result)), int(uint16(result >> 16)), nil
}

// sliceSelection returns the range of text that an edit control counts in
// UTF-16 units. It reports false when the range lies outside text, which
// means the control holds more text than one read carried.
func sliceSelection(text string, start, end int) (string, bool) {
  units := utf16.Encode([]rune(text))
  if start < 0 || end < 0 || start >= end || end > len(units) {
    return "", false
  }
  return string(utf16.Decode(units[start:end])), true
}

// readEditSelection reads a classic edit control: the whole text through
// WM_GETTEXT, then the offsets through EM_GETSEL.
func readEditSelection() (string, error) {
  hwnd := caretWindow()
  if hwnd == 0 {
    return "", errNoTextPattern
  }
  class := className(hwnd)
  if !editLikeClass(class) {
    return "", errNoTextPattern
  }

  text, err := windowText(hwnd)
  if err != nil || text == "" {
    logVerbosef("edit: no text %v", err)
    return "", errNoTextPattern
  }
  start, end, err := editSelection(hwnd)
  if err != nil {
    logVerbosef("edit: %v", err)
    return "", errNoTextPattern
  }
  selected, ok := sliceSelection(text, start, end)
  logVerbosef("edit: class=%s start=%d end=%d ok=%v", class, start, end, ok)
  if !ok {
    return "", errNoTextPattern
  }
  return selected, nil
}

// leftButtonDown reports whether the primary button is held, which means a
// drag is still in progress and the selection is not final.
func leftButtonDown() bool {
  r, _, _ := procGetAsyncKeyState.Call(vkLeftButton)
  return r&0x8000 != 0
}

// idleSince is how long the keyboard and mouse have been quiet.
func idleSince() time.Duration {
  var info struct {
    size uint32
    time uint32
  }
  info.size = uint32(unsafe.Sizeof(info))
  if r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
    // Without input timing, read rather than never read.
    return time.Hour
  }
  now, _, _ := procGetTickCount.Call()
  // Both are 32-bit tick counts that wrap together.
  return time.Duration(uint32(now)-info.time) * time.Millisecond
}
