//go:build windows

// The legacy MSAA half of the read: apps that expose their text through
// IAccessible but no UI Automation text pattern.
package windows

import (
  "log"
  "unsafe"

  "golang.org/x/sys/windows"
)

var (
  oleacc = windows.NewLazySystemDLL("oleacc.dll")

  procAccessibleObjectFromWindow = oleacc.NewProc("AccessibleObjectFromWindow")
)

const (
  objIDCaret  = 0xFFFFFFF8
  objIDClient = 0xFFFFFFFC

  vtI4       = 3
  vtDispatch = 9

  childIDSelf = 0

  // IAccessible vtable indices, after the seven IDispatch slots.
  accGetAccSelection = 19

  // IDispatch::Invoke, and what it needs: DISPID_ACC_NAME from oleacc.h,
  // LOCALE_USER_DEFAULT, and DISPATCH_METHOD|DISPATCH_PROPERTYGET, which is
  // the pair the automation docs give when a member may be either.
  dispatchInvoke    = 6
  dispIDAccName     = 0xFFFFEC45 // -5003
  localeUserDefault = 0x0400
  dispatchGetOrCall = 3

  // maxLegacyText guards against a provider that reports its whole document
  // as the selection: that is never what the toolbar should show.
  maxLegacyText = 4096
)

var iidIAccessible = windows.GUID{
  Data1: 0x618736E0, Data2: 0x3C3D, Data3: 0x11CF,
  Data4: [8]byte{0x81, 0x0C, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71},
}

// accessibleFromWindow is a window's legacy MSAA object.
func accessibleFromWindow(hwnd uintptr, objectID uint32) unsafe.Pointer {
  if hwnd == 0 {
    return nil
  }
  var p unsafe.Pointer
  hr, _, _ := procAccessibleObjectFromWindow.Call(
    hwnd, uintptr(objectID),
    uintptr(unsafe.Pointer(&iidIAccessible)), uintptr(unsafe.Pointer(&p)),
  )
  if failed(hr) || p == nil {
    return nil
  }
  return p
}

// readAccessibleSelection is the last resort: the legacy tree of the window,
// which older MFC, Delphi and Qt apps still expose when they expose no UIA
// text pattern.
func readAccessibleSelection() (string, error) {
  hwnd := targetWindow()
  if hwnd == 0 {
    return "", errNoTextPattern
  }

  for _, objectID := range []uint32{objIDClient, objIDCaret} {
    acc := accessibleFromWindow(hwnd, objectID)
    if acc == nil {
      continue
    }
    text, err := selectionFromAccessible(acc)
    comCall(acc, iUnknownRelease)
    if err != nil {
      logVerbosef("msaa: object=%#x %v", objectID, err)
      continue
    }
    if s := normalizeSelection(text); s != "" {
      logVerbosef("msaa: object=%#x hit len=%d", objectID, len(s))
      return s, nil
    }
  }
  return "", errNoTextPattern
}

func selectionFromAccessible(acc unsafe.Pointer) (string, error) {
  var v variant
  if hr := comCall(acc, accGetAccSelection, uintptr(unsafe.Pointer(&v))); failed(hr) {
    return "", errNoTextPattern
  }
  if v.vt == 0 { // VT_EMPTY: nothing selected.
    return "", errNoTextPattern
  }
  defer procVariantClear.Call(uintptr(unsafe.Pointer(&v)))

  switch v.vt {
  case vtI4:
    // A child id, resolved by asking the parent for that child's name.
    return accName(acc, *(*int32)(unsafe.Pointer(&v.value)))
  case vtDispatch:
    // A selected object: its own name is the text.
    return accName(v.value, childIDSelf)
  }

  logVerbosef("msaa: selection vt=%d unsupported", v.vt)
  return "", errNoTextPattern
}

// dispParams is DISPPARAMS: the arguments of one IDispatch::Invoke.
type dispParams struct {
  rgvarg            unsafe.Pointer // VARIANTARG array
  rgdispidNamedArgs unsafe.Pointer
  cArgs             uint32
  cNamedArgs        uint32
}

var iidNull windows.GUID

// accName reads one accessible name through IDispatch::Invoke.
//
// IAccessible's own get_accName takes a VARIANT by value, and the x64 rules
// for passing a 16-byte struct through a raw vtable call are easy to get
// wrong. Invoke takes everything through pointers, so nothing depends on
// that, and IAccessible is an IDispatch, so its vtable already has it.
func accName(dispatch unsafe.Pointer, childID int32) (string, error) {
  if dispatch == nil {
    return "", errNoTextPattern
  }

  child := variant{vt: vtI4}
  *(*int32)(unsafe.Pointer(&child.value)) = childID

  params := dispParams{rgvarg: unsafe.Pointer(&child), cArgs: 1}
  var result variant
  hr := comCall(dispatch, dispatchInvoke,
    dispIDAccName, uintptr(unsafe.Pointer(&iidNull)), localeUserDefault,
    dispatchGetOrCall,
    uintptr(unsafe.Pointer(&params)), uintptr(unsafe.Pointer(&result)), 0, 0)
  if failed(hr) {
    logVerbosef("msaa: Invoke(accName,%d) hr=%#x", childID, uint32(hr))
    return "", errNoTextPattern
  }
  defer procVariantClear.Call(uintptr(unsafe.Pointer(&result)))

  if result.vt != vtBSTR || result.value == nil {
    return "", errNoTextPattern
  }
  s := variantString(&result)
  if len([]rune(s)) > maxLegacyText {
    log.Printf("selection: msaa name too large (%d runes), ignored", len([]rune(s)))
    return "", errNoTextPattern
  }
  return s, nil
}
