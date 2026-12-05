//go:build windows

package selection

import (
  "testing"
  "unsafe"

  "golang.org/x/sys/windows"
)

// VARIANT is 16 bytes on amd64 with the union at offset 8; elementInfo reads
// both VT_I4 and VT_BSTR through that layout.
func TestVariantLayout(t *testing.T) {
  if size := unsafe.Sizeof(variant{}); size != 16 {
    t.Fatalf("variant size = %d, want 16", size)
  }
  if off := unsafe.Offsetof(variant{}.value); off != 8 {
    t.Fatalf("variant value offset = %d, want 8", off)
  }
}

// UIA refuses the handler (E_NOINTERFACE) unless QI answers the handler IID
// and IAgileObject; anything else must be declined or COM tries to marshal.
func TestFocusHandlerQueryInterface(t *testing.T) {
  var out uintptr
  for _, iid := range []windows.GUID{iidIUnknown, iidIAgileObject, iidFocusChangedHandler} {
    out = 0
    if hr := handlerQueryInterface(0x1234, &iid, unsafe.Pointer(&out)); hr != sOK || out != 0x1234 {
      t.Fatalf("QI %v: hr=%#x out=%#x", iid, hr, out)
    }
  }

  var unknown windows.GUID
  if hr := handlerQueryInterface(0x1234, &unknown, unsafe.Pointer(&out)); hr != eNoInterface {
    t.Fatalf("unknown IID: hr=%#x, want %#x", hr, eNoInterface)
  }
}
