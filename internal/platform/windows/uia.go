//go:build windows

package windows

import (
  "errors"
  "fmt"
  "log"
  "os"
  "strings"
  "syscall"
  "time"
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
  // The desktop root the selection-changed handler is registered on.
  automationRoot unsafe.Pointer
  // The control view walker, kept for the ancestor walk.
  controlWalker unsafe.Pointer

  focusHandlerVtable = [4]uintptr{
    syscall.NewCallback(handlerQueryInterface),
    syscall.NewCallback(handlerAddRef),
    syscall.NewCallback(handlerRelease),
    syscall.NewCallback(handlerFocusChanged),
  }
  focusHandler = struct{ vtable *[4]uintptr }{&focusHandlerVtable}
)

// verboseLog traces every COM step of the read. Set QTOOLBAR_DEBUG=1 to turn
// it on; the selection result is logged either way.
var verboseLog = os.Getenv("QTOOLBAR_DEBUG") != ""

func logVerbosef(format string, args ...any) {
  if verboseLog {
    log.Printf("selection: "+format, args...)
  }
}

const (
  clsctxInprocServer = 1
  coinitApartment    = 2

  uiaTextPatternID = 10014

  uiaControlTypePropertyID = 30003
  uiaNamePropertyID        = 30005
  uiaClassNamePropertyID   = 30012

  // UIA_Text_TextSelectionChangedEventId
  uiaTextSelectionChangedEventID = 20014
  // TreeScope_Subtree
  treeScopeSubtree = 7

  vtBSTR = 8
)

// IUnknown, at the head of every vtable we call by index.
const iUnknownRelease = 2

// IUIAutomation vtable indices, from uiautomationclient.h.
//
// ElementFromPoint (7) is deliberately absent: it crashed inside
// UIAutomationCore in this app, so a point is resolved to a window and then
// to an element with ElementFromHandle, which does no hit-testing of its own.
const (
  automationGetRootElement              = 5
  automationElementFromHandle           = 6
  automationGetFocusedElement           = 8
  automationGetControlViewWalker        = 14
  automationAddAutomationEventHandler   = 32
  automationAddFocusChangedEventHandler = 39
)

// IUIAutomationElement vtable indices.
const (
  elementGetCurrentPropertyValue = 10
  elementGetCurrentPattern       = 16
  elementGetCurrentProcessId     = 20
  elementGetCurrentClassName     = 30
)

// IUIAutomationTreeWalker vtable indices.
const treeWalkerGetParentElement = 3

// IUIAutomationTextPattern vtable indices.
const textPatternGetSelection = 5

// IUIAutomationTextRange vtable indices.
const textRangeGetText = 12

// IUIAutomationTextRangeArray vtable indices.
const (
  textRangeArrayLength     = 3
  textRangeArrayGetElement = 4
)

// Ancestor walk bounds: a selection lives within a few levels of the element
// that holds it, and a hung provider must not stall the worker.
const (
  maxAncestorDepth = 12
  maxPointDepth    = 6
  ancestorDeadline = 250 * time.Millisecond
  pointDeadline    = 400 * time.Millisecond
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
  // IID_IUIAutomationFocusChangedEventHandler
  iidFocusChangedHandler = windows.GUID{
    Data1: 0xC270F6B5, Data2: 0x5C69, Data3: 0x4290,
    Data4: [8]byte{0x97, 0x45, 0x7A, 0x7F, 0x97, 0x16, 0x94, 0x68},
  }
  // IID_IUIAutomationEventHandler
  iidAutomationEventHandler = windows.GUID{
    Data1: 0x146C3C17, Data2: 0xF12E, Data3: 0x4E22,
    Data4: [8]byte{0x8C, 0x27, 0xF8, 0x94, 0xB9, 0xB7, 0x9C, 0x69},
  }
)

const (
  sOK          = 0
  eNoInterface = 0x80004002
)

// The handlers are stateless, so they claim IAgileObject and COM calls them
// directly instead of marshalling events onto our non-pumping STA thread.
// Answering either handler IID is safe: the objects hold no state.
func handlerQueryInterface(this uintptr, riid *windows.GUID, ppv unsafe.Pointer) uintptr {
  if *riid != iidIUnknown && *riid != iidIAgileObject &&
    *riid != iidFocusChangedHandler && *riid != iidAutomationEventHandler {
    return eNoInterface
  }
  *(*uintptr)(ppv) = this
  return sOK
}

func handlerAddRef(uintptr) uintptr  { return 2 }
func handlerRelease(uintptr) uintptr { return 1 }

// handlerFocusChanged only records the time. It runs on a UIA thread, and the
// apartment that owns the automation object is the worker's.
func handlerFocusChanged(uintptr, uintptr) uintptr {
  noteFocusEvent()
  return sOK
}

// initAutomation creates the UIA client once and registers the event handlers
// that make it a listener. Registering any handler is what makes
// UiaClientsAreListening() true, which in turn makes Chromium, Electron,
// Firefox and Qt build their accessibility tree; without it those apps expose
// no TextPattern at all.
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

  hr = comCall(automation, automationAddFocusChangedEventHandler, 0, uintptr(unsafe.Pointer(&focusHandler)))
  if failed(hr) {
    // Without the handler lazily enabled providers stay dark; already
    // enabled apps still work, so this is not fatal.
    log.Printf("selection: AddFocusChangedEventHandler hr=%#x", uint32(hr))
  }
  startSelectionEvents()
  return true
}

func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
  vtable := *(**[64]uintptr)(obj)
  fn := vtable[index]
  r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
  return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

// errNoTextPattern means the element has no text pattern at all, which is
// what a provider that is still building its tree reports.
var errNoTextPattern = errors.New("element has no text pattern")

// errNoSelection means nothing was selected where the reader looked. It is
// the ordinary outcome of a click, so it is not worth a log line.
var errNoSelection = errors.New("nothing is selected")

type variant struct {
  vt       uint16
  reserved [3]uint16
  value    unsafe.Pointer
}

func variantString(v *variant) string {
  if v.vt != vtBSTR || v.value == nil {
    return ""
  }
  return windows.UTF16PtrToString((*uint16)(v.value))
}

// elementInfo describes an element so a failed read can be traced to the
// control that held focus.
func elementInfo(element unsafe.Pointer) string {
  if element == nil {
    return "element=nil"
  }

  var controlType, name variant
  comCall(element, elementGetCurrentPropertyValue, uiaControlTypePropertyID, uintptr(unsafe.Pointer(&controlType)))
  comCall(element, elementGetCurrentPropertyValue, uiaNamePropertyID, uintptr(unsafe.Pointer(&name)))

  info := fmt.Sprintf("controlType=%d", *(*int32)(unsafe.Pointer(&controlType.value)))
  if s := variantString(&name); s != "" {
    info += fmt.Sprintf(" name=%q", s)
    procVariantClear.Call(uintptr(unsafe.Pointer(&name)))
  }
  if class := elementString(element, elementGetCurrentClassName); class != "" {
    info += fmt.Sprintf(" class=%q", class)
  }
  if pid, err := elementPID(element); err == nil {
    info += fmt.Sprintf(" pid=%d", pid)
  }
  return info
}

// elementString reads one BSTR property of an element.
func elementString(element unsafe.Pointer, index int) string {
  if element == nil {
    return ""
  }
  var bstr unsafe.Pointer
  if hr := comCall(element, index, uintptr(unsafe.Pointer(&bstr))); failed(hr) || bstr == nil {
    return ""
  }
  defer procSysFreeString.Call(uintptr(bstr))
  return windows.UTF16PtrToString((*uint16)(bstr))
}

func elementPID(element unsafe.Pointer) (uint32, error) {
  var pid int32
  if hr := comCall(element, elementGetCurrentProcessId, uintptr(unsafe.Pointer(&pid))); failed(hr) {
    return 0, errors.New("element process id unavailable")
  }
  return uint32(pid), nil
}

func elementOwnedByUs(element unsafe.Pointer) bool {
  pid, err := elementPID(element)
  return err == nil && pid == windows.GetCurrentProcessId()
}

func preview(s string) string {
  r := []rune(s)
  if len(r) > 80 {
    return string(r[:80]) + "…"
  }
  return s
}

// focusedElement is the element UIA considers focused, unless it belongs to
// us: focus can move to our own window between the gesture and the read.
func focusedElement() (unsafe.Pointer, error) {
  var element unsafe.Pointer
  hr := comCall(automation, automationGetFocusedElement, uintptr(unsafe.Pointer(&element)))
  if verboseLog {
    logVerbosef("GetFocusedElement hr=%#x ok=%v %s", uint32(hr), element != nil, elementInfo(element))
  }
  if failed(hr) || element == nil {
    return nil, errNoSelection
  }
  if elementOwnedByUs(element) {
    comCall(element, iUnknownRelease)
    return nil, errNoSelection
  }
  return element, nil
}

// elementFromHandle is the UIA element of a window, whoever owns it.
func elementFromHandle(hwnd uintptr) (unsafe.Pointer, error) {
  if hwnd == 0 {
    return nil, errNoSelection
  }
  var element unsafe.Pointer
  hr := comCall(automation, automationElementFromHandle, hwnd, uintptr(unsafe.Pointer(&element)))
  logVerbosef("ElementFromHandle(%#x) hr=%#x ok=%v", hwnd, uint32(hr), element != nil)
  if failed(hr) || element == nil {
    return nil, errNoSelection
  }
  return element, nil
}

func viewWalker() unsafe.Pointer {
  if controlWalker != nil {
    return controlWalker
  }
  var w unsafe.Pointer
  if hr := comCall(automation, automationGetControlViewWalker, uintptr(unsafe.Pointer(&w))); failed(hr) || w == nil {
    return nil
  }
  controlWalker = w
  return w
}

func parentElement(element unsafe.Pointer) unsafe.Pointer {
  w := viewWalker()
  if w == nil || element == nil {
    return nil
  }
  var parent unsafe.Pointer
  if hr := comCall(w, treeWalkerGetParentElement, uintptr(element), uintptr(unsafe.Pointer(&parent))); failed(hr) {
    return nil
  }
  return parent
}

// selectionFromElement reads the selected text of one element through
// IUIAutomationTextPattern. It reports errNoTextPattern when the element has
// no text pattern, which is the usual case for anything that is not text.
func selectionFromElement(element unsafe.Pointer) (string, error) {
  if element == nil {
    return "", errNoSelection
  }

  var pattern unsafe.Pointer
  hr := comCall(element, elementGetCurrentPattern, uiaTextPatternID, uintptr(unsafe.Pointer(&pattern)))
  if verboseLog {
    logVerbosef("GetCurrentPattern(%d) hr=%#x ok=%v %s", uiaTextPatternID, uint32(hr), pattern != nil, elementInfo(element))
  }
  if failed(hr) || pattern == nil {
    return "", errNoTextPattern
  }
  defer comCall(pattern, iUnknownRelease)

  var ranges unsafe.Pointer
  hr = comCall(pattern, textPatternGetSelection, uintptr(unsafe.Pointer(&ranges)))
  logVerbosef("TextPattern.GetSelection hr=%#x ok=%v", uint32(hr), ranges != nil)
  if failed(hr) || ranges == nil {
    return "", errNoSelection
  }
  defer comCall(ranges, iUnknownRelease)

  return textFromRanges(ranges)
}

func textFromRanges(ranges unsafe.Pointer) (string, error) {
  var count int32
  hr := comCall(ranges, textRangeArrayLength, uintptr(unsafe.Pointer(&count)))
  logVerbosef("TextRangeArray.Length hr=%#x count=%d", uint32(hr), count)
  if failed(hr) {
    return "", errors.New("selection length failed")
  }

  var text strings.Builder
  for i := int32(0); i < count; i++ {
    var textRange unsafe.Pointer
    hr = comCall(ranges, textRangeArrayGetElement, uintptr(i), uintptr(unsafe.Pointer(&textRange)))
    if failed(hr) || textRange == nil {
      logVerbosef("GetElement(%d) hr=%#x skipped", i, uint32(hr))
      continue
    }

    if s, ok := textOfRange(textRange); ok {
      logVerbosef("GetText(%d) len=%d", i, len(s))
      text.WriteString(s)
    } else {
      logVerbosef("GetText(%d) empty", i)
    }
    comCall(textRange, iUnknownRelease)
  }

  return text.String(), nil
}

// textOfRange reads the whole text of one range.
func textOfRange(textRange unsafe.Pointer) (string, bool) {
  var bstr unsafe.Pointer
  hr := comCall(textRange, textRangeGetText, ^uintptr(0), uintptr(unsafe.Pointer(&bstr)))
  if failed(hr) || bstr == nil {
    return "", false
  }
  defer procSysFreeString.Call(uintptr(bstr))
  return windows.UTF16PtrToString((*uint16)(bstr)), true
}

// readFocusedSelection is the direct case: the focused control has a text
// pattern and reports its selection.
func readFocusedSelection() (string, error) {
  element, err := focusedElement()
  if err != nil {
    return "", err
  }
  defer comCall(element, iUnknownRelease)
  return selectionFromElement(element)
}

// readAncestorSelection walks up from the focused element. It covers the case
// where focus sits on a child while the selection lives in the document above
// it, such as a page inside an iframe.
func readAncestorSelection() (string, error) {
  element, err := focusedElement()
  if err != nil {
    return "", err
  }
  parent := parentElement(element)
  comCall(element, iUnknownRelease)
  if parent == nil {
    return "", errNoTextPattern
  }
  return walkSelection(parent, maxAncestorDepth, time.Now().Add(ancestorDeadline))
}

// readPointSelection resolves where the gesture ended to a window and reads
// the element of that window. It covers the case the focused element cannot:
// the selection was made somewhere focus is not, such as a page whose address
// bar has focus, or a document pane beside a toolbar.
//
// The window chain is walked deepest first, because the render or edit window
// is where the text lives, and each window's element is tried with its own
// ancestors.
func readPointSelection(p point) (string, error) {
  hwnd := windowFromPoint(p)
  logVerbosef("WindowFromPoint(%d,%d) hwnd=%#x class=%q", p.X, p.Y, hwnd, className(hwnd))

  // One deadline for the whole chain, so a slow provider cannot multiply it.
  deadline := time.Now().Add(pointDeadline)
  for depth := 0; hwnd != 0 && depth < maxWindowChain; depth++ {
    if windowOwnedByUs(hwnd) {
      return "", errNoSelection
    }
    element, err := elementFromHandle(hwnd)
    if err == nil {
      text, err := walkSelection(element, maxPointDepth, deadline)
      if err == nil && normalizeSelection(text) != "" {
        return text, nil
      }
    }
    hwnd = parentWindow(hwnd)
  }
  return "", errNoTextPattern
}

// walkSelection tries an element and its ancestors, taking over the reference.
func walkSelection(element unsafe.Pointer, maxDepth int, deadline time.Time) (string, error) {
  for depth := 0; ; depth++ {
    if element == nil {
      return "", errNoTextPattern
    }
    if depth >= maxDepth || time.Now().After(deadline) {
      comCall(element, iUnknownRelease)
      logVerbosef("ancestor walk stopped at depth=%d", depth)
      return "", errNoTextPattern
    }
    if elementOwnedByUs(element) {
      comCall(element, iUnknownRelease)
      return "", errNoTextPattern
    }

    text, err := selectionFromElement(element)
    if err == nil && normalizeSelection(text) != "" {
      logVerbosef("ancestor depth=%d hit", depth)
      comCall(element, iUnknownRelease)
      return text, nil
    }

    parent := parentElement(element)
    comCall(element, iUnknownRelease)
    element = parent
  }
}

// logSelectionResult traces one completed read. The tier names which reader
// answered, so an app that reads nothing shows where to look.
func logSelectionResult(tier, reason, text string) {
  log.Printf("selection: tier=%s reason=%s len=%d", tier, reason, len(text))
  logVerbosef("selection: preview=%q", preview(text))
}
