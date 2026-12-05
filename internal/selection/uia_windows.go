//go:build windows

package selection

import (
	"errors"
	"fmt"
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
)

const (
	clsctxInprocServer = 1
	coinitApartment    = 2
	uiaTextPatternID   = 10014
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
)

func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
	vtable := *(**[64]uintptr)(obj)
	fn := vtable[index]
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

// readSelection reads the focused element's selected text through UI
// Automation. It must run on a thread initialized for COM; the worker
// locks one.
func readSelection() (string, error) {
	// A second init on the same thread returns S_FALSE, which is harmless.
	_ = windows.CoInitializeEx(0, coinitApartment)

	var automation unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidCUIAutomation)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIUIAutomation)), uintptr(unsafe.Pointer(&automation)),
	)
	if failed(hr) || automation == nil {
		return "", fmt.Errorf("CoCreateInstance failed: %#x", uint32(hr))
	}
	defer comCall(automation, 2)

	var element unsafe.Pointer
	if hr = comCall(automation, 8, uintptr(unsafe.Pointer(&element))); failed(hr) || element == nil {
		return "", errors.New("no focused element")
	}
	defer comCall(element, 2)

	var pattern unsafe.Pointer
	if hr = comCall(element, 16, uiaTextPatternID, uintptr(unsafe.Pointer(&pattern))); failed(hr) || pattern == nil {
		return "", errors.New("element has no text pattern")
	}
	defer comCall(pattern, 2)

	var ranges unsafe.Pointer
	if hr = comCall(pattern, 5, uintptr(unsafe.Pointer(&ranges))); failed(hr) || ranges == nil {
		return "", errors.New("text pattern has no selection")
	}
	defer comCall(ranges, 2)

	var count int32
	if hr = comCall(ranges, 3, uintptr(unsafe.Pointer(&count))); failed(hr) {
		return "", errors.New("selection length failed")
	}

	var text strings.Builder
	for i := int32(0); i < count; i++ {
		var textRange unsafe.Pointer
		if hr = comCall(ranges, 4, uintptr(i), uintptr(unsafe.Pointer(&textRange))); failed(hr) || textRange == nil {
			continue
		}

		var bstr unsafe.Pointer
		hr = comCall(textRange, 12, ^uintptr(0), uintptr(unsafe.Pointer(&bstr)))
		if !failed(hr) && bstr != nil {
			text.WriteString(windows.UTF16PtrToString((*uint16)(bstr)))
			procSysFreeString.Call(uintptr(bstr))
		}
		comCall(textRange, 2)
	}

	return text.String(), nil
}
