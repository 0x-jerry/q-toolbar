//go:build windows

package selection

import (
  "errors"
  "fmt"
  "log"
  "strings"
  "syscall"
  "unsafe"

  "golang.org/x/sys/windows"
)

var (
  ole32    = windows.NewLazySystemDLL("ole32.dll")
  oleaut32 = windows.NewLazySystemDLL("oleaut32.dll")

  procCoCreateInstance = ole32.NewProc("CoCreateInstance")
  procSysFreeString    = oleaut32.NewProc("SysFreeString")
  procVariantClear     = oleaut32.NewProc("VariantClear")

  // Kept for the process lifetime: releasing it drops the client-listening
  // state that lazy accessibility providers wait for.
  automation unsafe.Pointer

  focusHandlerVtable = [4]uintptr{
    syscall.NewCallback(handlerQueryInterface),
    syscall.NewCallback(handlerAddRef),
    syscall.NewCallback(handlerRelease),
    syscall.NewCallback(handlerFocusChanged),
  }
  focusHandler = struct{ vtable *[4]uintptr }{&focusHandlerVtable}
)

// verboseLog traces every COM step of the read. Flip it to true while
// debugging; the selection result is logged either way.
var verboseLog = false

func logVerbosef(format string, args ...any) {
  if verboseLog {
    log.Printf("selection: "+format, args...)
  }
}

const (
  clsctxInprocServer = 1
  coinitApartment    = 2
  uiaTextPatternID   = 10014

  uiaControlTypePropertyID = 30003
  uiaNamePropertyID        = 30005

  vtBSTR = 8
)

var (
  clsidCUIAutomation = windows.GUID{
    Data1: 0xFF48DBA4, Data2: 0x60EF, Data3: 0x4201,
    Data4: [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E},
  }
  iidIUIAutomation = windows.GUID{
    Data1: 0x30CBE57D, Data2: 0xD9D0, Data3: 0x452A,
    Data4: [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE},
  }
  iidIUnknown = windows.GUID{
    Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
  }
  iidIAgileObject = windows.GUID{
    Data1: 0x94EA2B94, Data2: 0xE9CC, Data3: 0x49E0,
    Data4: [8]byte{0xC0, 0xFF, 0xEE, 0x64, 0xCA, 0x8F, 0x5B, 0x90},
  }
  iidFocusChangedHandler = windows.GUID{
    Data1: 0xC270F6B5, Data2: 0x5C69, Data3: 0x4290,
    Data4: [8]byte{0x97, 0x45, 0x7A, 0x7F, 0x97, 0x16, 0x94, 0x68},
  }
)

const (
  sOK          = 0
  eNoInterface = 0x80004002
)

// The handler is stateless, so it claims IAgileObject and COM calls it
// directly instead of marshalling events onto our non-pumping STA thread.
func handlerQueryInterface(this uintptr, riid *windows.GUID, ppv unsafe.Pointer) uintptr {
  if *riid != iidIUnknown && *riid != iidIAgileObject && *riid != iidFocusChangedHandler {
    return eNoInterface
  }
  *(*uintptr)(ppv) = this
  return sOK
}

func handlerAddRef(uintptr) uintptr  { return 2 }
func handlerRelease(uintptr) uintptr { return 1 }

func handlerFocusChanged(uintptr, uintptr) uintptr { return sOK }

// initAutomation creates the UIA client once and registers a no-op focus
// handler. Registering any handler is what makes UiaClientsAreListening()
// true, which in turn makes Chromium, Electron, Firefox and Qt build their
// accessibility tree; without it those apps expose no TextPattern at all.
func initAutomation() bool {
  if automation != nil {
    return true
  }

  var p unsafe.Pointer
  hr, _, _ := procCoCreateInstance.Call(
    uintptr(unsafe.Pointer(&clsidCUIAutomation)), 0, clsctxInprocServer,
    uintptr(unsafe.Pointer(&iidIUIAutomation)), uintptr(unsafe.Pointer(&p)),
  )
  logVerbosef("CoCreateInstance IUIAutomation hr=%#x ok=%v", uint32(hr), p != nil)
  if failed(hr) || p == nil {
    return false
  }
  automation = p

  hr = comCall(automation, 39, 0, uintptr(unsafe.Pointer(&focusHandler)))
  if failed(hr) {
    // Without the handler lazily enabled providers stay dark; already
    // enabled apps still work, so this is not fatal.
    log.Printf("selection: AddFocusChangedEventHandler hr=%#x", uint32(hr))
  }
  return true
}

func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
  vtable := *(**[64]uintptr)(obj)
  fn := vtable[index]
  r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
  return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

var errNoTextPattern = errors.New("element has no text pattern")

type variant struct {
  vt       uint16
  reserved [3]uint16
  value    unsafe.Pointer
}

// elementInfo describes the focused element so a failed pattern lookup can be
// traced to the control that held focus.
func elementInfo(element unsafe.Pointer) string {
  if element == nil {
    return "element=nil"
  }

  var controlType, name variant
  comCall(element, 10, uiaControlTypePropertyID, uintptr(unsafe.Pointer(&controlType)))
  comCall(element, 10, uiaNamePropertyID, uintptr(unsafe.Pointer(&name)))

  info := fmt.Sprintf("controlType=%d", *(*int32)(unsafe.Pointer(&controlType.value)))
  if name.vt == vtBSTR && name.value != nil {
    info += fmt.Sprintf(" name=%q", windows.UTF16PtrToString((*uint16)(name.value)))
    procVariantClear.Call(uintptr(unsafe.Pointer(&name)))
  }
  return info
}

func preview(s string) string {
  r := []rune(s)
  if len(r) > 80 {
    return string(r[:80]) + "…"
  }
  return s
}

// readSelection reads the focused element's selected text through UI
// Automation. It must run on a thread initialized for COM; the worker
// locks one.
func readSelection() (string, error) {
  hwnd := windows.GetForegroundWindow()
  var pid uint32
  windows.GetWindowThreadProcessId(hwnd, &pid)
  logVerbosef("foreground hwnd=%#x pid=%d", hwnd, pid)

  if !initAutomation() {
    return "", errors.New("UI Automation unavailable")
  }

  var element unsafe.Pointer
  hr := comCall(automation, 8, uintptr(unsafe.Pointer(&element)))
  if verboseLog {
    logVerbosef("GetFocusedElement hr=%#x ok=%v %s", uint32(hr), element != nil, elementInfo(element))
  }
  if failed(hr) || element == nil {
    return "", errors.New("no focused element")
  }
  defer comCall(element, 2)

  var elementPid int32
  if hr := comCall(element, 20, uintptr(unsafe.Pointer(&elementPid))); !failed(hr) && uint32(elementPid) == windows.GetCurrentProcessId() {
    // Focus can move to our own window between the gesture and this read.
    return "", errors.New("focused element belongs to this process")
  }

  var pattern unsafe.Pointer
  hr = comCall(element, 16, uiaTextPatternID, uintptr(unsafe.Pointer(&pattern)))
  logVerbosef("GetCurrentPattern(%d) hr=%#x ok=%v", uiaTextPatternID, uint32(hr), pattern != nil)
  if failed(hr) || pattern == nil {
    return "", errNoTextPattern
  }
  defer comCall(pattern, 2)

  var ranges unsafe.Pointer
  hr = comCall(pattern, 5, uintptr(unsafe.Pointer(&ranges)))
  logVerbosef("TextPattern.GetSelection hr=%#x ok=%v", uint32(hr), ranges != nil)
  if failed(hr) || ranges == nil {
    return "", errors.New("text pattern has no selection")
  }
  defer comCall(ranges, 2)

  var count int32
  hr = comCall(ranges, 3, uintptr(unsafe.Pointer(&count)))
  logVerbosef("TextRangeArray.Length hr=%#x count=%d", uint32(hr), count)
  if failed(hr) {
    return "", errors.New("selection length failed")
  }

  var text strings.Builder
  for i := int32(0); i < count; i++ {
    var textRange unsafe.Pointer
    hr = comCall(ranges, 4, uintptr(i), uintptr(unsafe.Pointer(&textRange)))
    if failed(hr) || textRange == nil {
      logVerbosef("GetElement(%d) hr=%#x skipped", i, uint32(hr))
      continue
    }

    var bstr unsafe.Pointer
    hr = comCall(textRange, 12, ^uintptr(0), uintptr(unsafe.Pointer(&bstr)))
    if !failed(hr) && bstr != nil {
      s := windows.UTF16PtrToString((*uint16)(bstr))
      logVerbosef("GetText(%d) hr=%#x len=%d", i, uint32(hr), len(s))
      text.WriteString(s)
      procSysFreeString.Call(uintptr(bstr))
    } else {
      logVerbosef("GetText(%d) hr=%#x empty", i, uint32(hr))
    }
    comCall(textRange, 2)
  }

  log.Printf("selection: text len=%d", text.Len())
  logVerbosef("selection: preview=%q", preview(text.String()))
  return text.String(), nil
}
